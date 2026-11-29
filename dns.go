// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

package kasapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// DNSService wraps the KAS DNS actions (get/add/update/delete_dns_settings).
type DNSService struct {
	c *Client
}

// DNSRecord is a single record in a KAS-hosted zone.
type DNSRecord struct {
	ID   string // assigned by KAS ("record_id")
	Zone string // zone host, e.g. "example.com" (trailing dot optional)
	Name string // record name relative to the zone; "" for the apex
	Type string // A, AAAA, CNAME, MX, TXT, SRV, NS, CAA, ...
	Data string // record payload
	Aux  int    // auxiliary value (MX priority, SRV weight); 0 otherwise

	// Changeable reports whether KAS allows modifying this record. System
	// records (e.g. default NS) are read-only.
	Changeable bool
	// Deletable reports whether KAS allows deleting this record.
	Deletable bool
}

func dnsRecordFrom(zone string, m map[string]any) DNSRecord {
	return DNSRecord{
		ID:         asString(m["record_id"]),
		Zone:       strings.TrimSuffix(normalizeZone(zone), "."),
		Name:       asString(m["record_name"]),
		Type:       asString(m["record_type"]),
		Data:       asString(m["record_data"]),
		Aux:        asInt(m["record_aux"]),
		Changeable: isYes(m["record_changeable"]),
		// The field name carries the API's spelling.
		Deletable: isYes(m["record_deleteable"]),
	}
}

// normalizeZone ensures the trailing dot KAS expects in zone_host.
func normalizeZone(zone string) string {
	zone = strings.TrimSpace(zone)
	if zone != "" && !strings.HasSuffix(zone, ".") {
		zone += "."
	}
	return zone
}

// List returns all records of a zone.
func (s *DNSService) List(ctx context.Context, zone string) ([]DNSRecord, error) {
	items, err := s.c.list(ctx, "get_dns_settings", map[string]any{
		"zone_host": normalizeZone(zone),
	})
	if err != nil {
		return nil, fmt.Errorf("listing DNS records for %q: %w", zone, err)
	}
	records := make([]DNSRecord, 0, len(items))
	for _, m := range items {
		records = append(records, dnsRecordFrom(zone, m))
	}
	return records, nil
}

// Get returns a single record by id, or ErrNotFound.
func (s *DNSService) Get(ctx context.Context, zone, id string) (*DNSRecord, error) {
	if id == "" {
		return nil, errors.New("kasapi: DNS record id must not be empty")
	}
	items, err := s.c.getOne(ctx, "get_dns_settings", map[string]any{
		"zone_host": normalizeZone(zone),
		"record_id": id,
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reading DNS record %s: %w", id, err)
	}
	for _, m := range items {
		if rec := dnsRecordFrom(zone, m); rec.ID == id {
			return &rec, nil
		}
	}
	return nil, ErrNotFound
}

// Create adds a record and returns its new record id. It creates a second
// record when an identical one exists already; Ensure does not.
func (s *DNSService) Create(ctx context.Context, r DNSRecord) (string, error) {
	ret, err := s.c.Exec(ctx, "add_dns_settings", map[string]any{
		"zone_host":   normalizeZone(r.Zone),
		"record_type": strings.ToUpper(r.Type),
		"record_name": r.Name,
		"record_data": r.Data,
		"record_aux":  r.Aux,
	})
	if err != nil {
		return "", fmt.Errorf("creating DNS record %s %s.%s: %w", r.Type, r.Name, r.Zone, err)
	}

	if id := createdID(ret); id != "" {
		return id, nil // ReturnInfo carries the new record id
	}

	// Fallback: re-read the zone and match the record just created. Two
	// identical records leave no way to tell which one is new.
	matches, err := s.identical(ctx, r)
	if err != nil {
		return "", fmt.Errorf("record created but id lookup failed: %w", err)
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("kasapi: record created but not found in zone %q afterwards", r.Zone)
	case 1:
		return matches[0].ID, nil
	}
	ids := make([]string, len(matches))
	for i, m := range matches {
		ids[i] = m.ID
	}
	return "", fmt.Errorf("kasapi: record created but its id is ambiguous: zone %q holds %d identical %s records named %q (ids %s)",
		r.Zone, len(matches), strings.ToUpper(r.Type), r.Name, strings.Join(ids, ", "))
}

// Find returns the records of zone that match on name, type and data. Name
// always counts, "" being the apex; an empty Type or Data matches any value.
// Type compares case-insensitively. Other fields of match are ignored.
func (s *DNSService) Find(ctx context.Context, zone string, match DNSRecord) ([]DNSRecord, error) {
	records, err := s.List(ctx, zone)
	if err != nil {
		return nil, err
	}
	var out []DNSRecord
	for _, rec := range records {
		if rec.Name == match.Name &&
			(match.Type == "" || strings.EqualFold(rec.Type, match.Type)) &&
			(match.Data == "" || rec.Data == match.Data) {
			out = append(out, rec)
		}
	}
	return out, nil
}

// Ensure returns the id of the record in r.Zone with the same name, type,
// data and aux as r, and creates the record when there is none. It is the
// idempotent choice for ACME DNS-01 TXT records: a retried challenge finds
// the record of the first attempt instead of adding a duplicate.
//
// The lookup and the create are two calls; another client adding the same
// record in between still yields a duplicate. Data compares exactly; that
// get_dns_settings returns TXT data as add_dns_settings received it, without
// added quotes, is not verified against a live account.
func (s *DNSService) Ensure(ctx context.Context, r DNSRecord) (string, error) {
	matches, err := s.identical(ctx, r)
	if err != nil {
		return "", err
	}
	if len(matches) > 0 {
		return matches[0].ID, nil
	}
	return s.Create(ctx, r)
}

// identical returns the records of r.Zone equal to r in name, type, data and
// aux.
func (s *DNSService) identical(ctx context.Context, r DNSRecord) ([]DNSRecord, error) {
	if r.Type == "" {
		return nil, errors.New("kasapi: DNS record type must not be empty")
	}
	found, err := s.Find(ctx, r.Zone, DNSRecord{Name: r.Name, Type: r.Type, Data: r.Data})
	if err != nil {
		return nil, err
	}
	var out []DNSRecord
	for _, rec := range found {
		if rec.Data == r.Data && rec.Aux == r.Aux {
			out = append(out, rec)
		}
	}
	return out, nil
}

// Update modifies name, data and aux of a record. The type is immutable in the
// KAS API; recreate the record to change it.
func (s *DNSService) Update(ctx context.Context, r DNSRecord) error {
	if r.ID == "" {
		return errors.New("kasapi: DNS record id must not be empty")
	}
	err := s.c.update(ctx, "update_dns_settings", map[string]any{
		"record_id":   r.ID,
		"record_name": r.Name,
		"record_data": r.Data,
		"record_aux":  r.Aux,
	})
	return wrapHostErr("updating DNS record", r.ID, err)
}

// Delete removes a record by id. Deleting an already absent record returns
// ErrNotFound.
func (s *DNSService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("kasapi: DNS record id must not be empty")
	}
	err := s.c.remove(ctx, "delete_dns_settings", map[string]any{"record_id": id})
	return wrapHostErr("deleting DNS record", id, err)
}
