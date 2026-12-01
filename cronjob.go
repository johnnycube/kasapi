// Copyright 2026 The kasapi Authors
// SPDX-License-Identifier: Apache-2.0

package kasapi

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

// CronjobService wraps the KAS cronjob actions (get/add/update/delete_cronjob).
type CronjobService struct {
	c *Client
}

// Cronjob requests a URL on a schedule. Empty schedule fields are sent as "*".
// Active is sent as given; the zero value is an inactive job.
type Cronjob struct {
	ID      string // KAS-assigned id
	Comment string // free text; KAS requires one
	// Protocol is "http" or "https"; empty means "https".
	Protocol string
	// URL without the protocol, e.g. "example.com/cron.php".
	URL string

	Minute     string
	Hour       string
	DayOfMonth string
	Month      string
	DayOfWeek  string // 0-7, Sunday is 0 or 7

	// HTTPUser is the HTTP basic auth user. Its password is passed to Create
	// and Update separately and never read back.
	HTTPUser string

	// MailAddress receives the output of each run.
	MailAddress string
	// MailCondition suppresses the mail when the output contains this word.
	MailCondition string
	// MailSubject is "default" or "comment", which uses Comment as subject.
	MailSubject string

	Active bool
}

func cronjobFrom(m map[string]any) Cronjob {
	return Cronjob{
		ID:         asString(m["cronjob_id"]),
		Comment:    asString(m["cronjob_comment"]),
		Protocol:   asString(m["protocol"]),
		URL:        asString(m["http_url"]),
		Minute:     asString(m["minute"]),
		Hour:       asString(m["hour"]),
		DayOfMonth: asString(m["day_of_month"]),
		Month:      asString(m["month"]),
		DayOfWeek:  asString(m["day_of_week"]),
		HTTPUser:   asString(m["http_user"]),
		// The response field is mail_adress, the request parameter mail_address.
		MailAddress:   asString(m["mail_adress"]),
		MailCondition: asString(m["mail_condition"]),
		MailSubject:   asString(m["mail_subject"]),
		Active:        isYes(m["is_active"]),
	}
}

func (j Cronjob) validate(httpPassword string) error {
	if err := validateCronURL(j.URL); err != nil {
		return err
	}
	if err := validateCronComment(j.Comment); err != nil {
		return err
	}
	if err := validateCronProtocol(j.Protocol); err != nil {
		return err
	}
	if j.MailSubject != "" {
		if err := validateCronMailSubject(j.MailSubject); err != nil {
			return err
		}
	}
	if httpPassword != "" && j.HTTPUser == "" {
		return errors.New("kasapi: cronjob HTTP password needs an HTTP user")
	}
	return validateCronMail(j.MailAddress)
}

func validateCronURL(url string) error {
	if strings.TrimSpace(url) == "" {
		return errors.New("kasapi: cronjob URL must not be empty")
	}
	if strings.Contains(url, "://") {
		return fmt.Errorf("kasapi: cronjob URL %q must not carry a protocol; set Protocol instead", url)
	}
	return nil
}

func validateCronComment(comment string) error {
	if strings.TrimSpace(comment) == "" {
		return errors.New("kasapi: cronjob comment must not be empty")
	}
	return nil
}

func validateCronProtocol(protocol string) error {
	switch protocol {
	case "", "http", "https":
		return nil
	}
	return fmt.Errorf("kasapi: cronjob protocol must be http or https, got %q", protocol)
}

func validateCronMailSubject(subject string) error {
	switch subject {
	case "default", "comment":
		return nil
	}
	return fmt.Errorf("kasapi: cronjob mail subject must be default or comment, got %q", subject)
}

func validateCronMail(address string) error {
	if address == "" {
		return nil
	}
	if _, err := mail.ParseAddress(address); err != nil {
		return fmt.Errorf("kasapi: invalid cronjob mail address %q: %w", address, err)
	}
	return nil
}

func orHTTPS(protocol string) string {
	if protocol == "" {
		return "https"
	}
	return protocol
}

func orStar(field string) string {
	if strings.TrimSpace(field) == "" {
		return "*"
	}
	return field
}

// params renders the request parameters Create and Update share.
func (j Cronjob) params(httpPassword string) map[string]any {
	params := map[string]any{
		"protocol":        orHTTPS(j.Protocol),
		"http_url":        j.URL,
		"cronjob_comment": j.Comment,
		"minute":          orStar(j.Minute),
		"hour":            orStar(j.Hour),
		"day_of_month":    orStar(j.DayOfMonth),
		"month":           orStar(j.Month),
		"day_of_week":     orStar(j.DayOfWeek),
		"is_active":       yn(j.Active),
	}
	// The user alone would clear the stored password.
	if j.HTTPUser != "" && httpPassword != "" {
		params["http_user"] = j.HTTPUser
		params["http_password"] = httpPassword
	}
	if j.MailAddress != "" {
		params["mail_address"] = j.MailAddress
	}
	if j.MailCondition != "" {
		params["mail_condition"] = j.MailCondition
	}
	if j.MailSubject != "" {
		params["mail_subject"] = j.MailSubject
	}
	return params
}

// List returns all cronjobs of the KAS account.
func (s *CronjobService) List(ctx context.Context) ([]Cronjob, error) {
	items, err := s.c.list(ctx, "get_cronjobs", map[string]any{})
	if err != nil {
		return nil, fmt.Errorf("listing cronjobs: %w", err)
	}
	jobs := make([]Cronjob, 0, len(items))
	for _, m := range items {
		jobs = append(jobs, cronjobFrom(m))
	}
	return jobs, nil
}

// Get returns the cronjob with the given id, or ErrNotFound.
func (s *CronjobService) Get(ctx context.Context, id string) (*Cronjob, error) {
	if id == "" {
		return nil, errors.New("kasapi: cronjob id must not be empty")
	}
	items, err := s.c.getOne(ctx, "get_cronjobs", map[string]any{"cronjob_id": id})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reading cronjob %s: %w", id, err)
	}
	for _, m := range items {
		if job := cronjobFrom(m); job.ID == id {
			return &job, nil
		}
	}
	return nil, ErrNotFound
}

// Create adds a cronjob and returns the KAS-assigned id. httpPassword is the
// basic auth password of j.HTTPUser; both or neither must be set.
func (s *CronjobService) Create(ctx context.Context, j Cronjob, httpPassword string) (string, error) {
	if err := j.validate(httpPassword); err != nil {
		return "", err
	}
	if j.HTTPUser != "" && httpPassword == "" {
		return "", errors.New("kasapi: cronjob HTTP user needs an HTTP password")
	}
	ret, err := s.c.Exec(ctx, "add_cronjob", j.params(httpPassword))
	if err != nil {
		return "", fmt.Errorf("creating cronjob %q: %w", j.Comment, err)
	}
	id := createdID(ret)
	if id == "" {
		return "", fmt.Errorf("kasapi: cronjob %q created but KAS returned no id", j.Comment)
	}
	return id, nil
}

// CronjobUpdate changes a cronjob. Only the set fields are sent; the others
// keep their value at KAS.
type CronjobUpdate struct {
	Comment *string // must not be empty when set
	// Protocol is "http" or "https"; "" means "https".
	Protocol *string
	// URL without the protocol; must not be empty when set.
	URL *string

	// The schedule; "" is sent as "*".
	Minute     *string
	Hour       *string
	DayOfMonth *string
	Month      *string
	DayOfWeek  *string

	// HTTPUser sets the HTTP basic auth user. KAS takes user and password
	// together, so it needs the httpPassword argument of Update, and a
	// password needs the user.
	HTTPUser *string

	// MailAddress receives the output of each run. A set empty value is
	// sent as such; that KAS clears the field with it is not verified.
	MailAddress *string
	// MailCondition suppresses the mail when the output contains this word.
	// A set empty value is sent as such; that KAS clears the field with it
	// is not verified.
	MailCondition *string

	// MailSubject is "default" or "comment"; a set empty value is rejected.
	MailSubject *string

	Active *bool
}

func (u CronjobUpdate) isZero() bool {
	for _, f := range u.stringFields() {
		if f.value != nil {
			return false
		}
	}
	return u.Active == nil
}

// cronField is a string field of a CronjobUpdate and its request parameter.
type cronField struct {
	key   string
	value *string
}

func (u CronjobUpdate) stringFields() []cronField {
	return []cronField{
		{"cronjob_comment", u.Comment}, {"protocol", u.Protocol}, {"http_url", u.URL},
		{"minute", u.Minute}, {"hour", u.Hour}, {"day_of_month", u.DayOfMonth},
		{"month", u.Month}, {"day_of_week", u.DayOfWeek}, {"http_user", u.HTTPUser},
		{"mail_address", u.MailAddress}, {"mail_condition", u.MailCondition},
		{"mail_subject", u.MailSubject},
	}
}

func (u CronjobUpdate) validate(httpPassword string) error {
	checks := []struct {
		value *string
		check func(string) error
	}{
		{u.URL, validateCronURL}, {u.Comment, validateCronComment},
		{u.Protocol, validateCronProtocol}, {u.MailSubject, validateCronMailSubject},
		{u.MailAddress, validateCronMail},
	}
	for _, c := range checks {
		if c.value != nil {
			if err := c.check(*c.value); err != nil {
				return err
			}
		}
	}
	user := u.HTTPUser != nil && *u.HTTPUser != ""
	switch {
	case u.HTTPUser != nil && !user:
		return errors.New("kasapi: cronjob HTTP user must not be empty when set")
	case user && httpPassword == "":
		return errors.New("kasapi: cronjob HTTP user needs an HTTP password")
	case !user && httpPassword != "":
		return errors.New("kasapi: cronjob HTTP password needs an HTTP user")
	}
	return nil
}

// Update applies the set fields of u to the cronjob id. httpPassword is the
// basic auth password of u.HTTPUser; pass both or neither.
func (s *CronjobService) Update(ctx context.Context, id string, u CronjobUpdate, httpPassword string) error {
	if id == "" {
		return errors.New("kasapi: cronjob id must not be empty")
	}
	if u.isZero() {
		return errors.New("kasapi: no cronjob setting to update")
	}
	if err := u.validate(httpPassword); err != nil {
		return err
	}
	params := map[string]any{"cronjob_id": id}
	for _, f := range u.stringFields() {
		if f.value == nil {
			continue
		}
		switch v := *f.value; f.key {
		case "minute", "hour", "day_of_month", "month", "day_of_week":
			params[f.key] = orStar(v)
		case "protocol":
			params[f.key] = orHTTPS(v)
		default:
			params[f.key] = v
		}
	}
	if u.HTTPUser != nil {
		params["http_password"] = httpPassword
	}
	if u.Active != nil {
		params["is_active"] = yn(*u.Active)
	}
	return wrapHostErr("updating cronjob", id, s.c.update(ctx, "update_cronjob", params))
}

// Delete removes a cronjob by id.
func (s *CronjobService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("kasapi: cronjob id must not be empty")
	}
	err := s.c.remove(ctx, "delete_cronjob", map[string]any{"cronjob_id": id})
	return wrapHostErr("deleting cronjob", id, err)
}
