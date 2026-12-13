---
title: Flood protection and why KAS API calls are slow
linkTitle: Flood protection
weight: 110
description: The KAS API of all-inkl.com demands a pause after every call. How kasapi and kascli keep it, what flood_protection means, and how to work with many records.
---

The KAS API names a pause in every answer, `KasFloodDelay`, in seconds. A call that arrives before the pause is over
gets the fault `flood_protection` instead of a result. kasapi waits, so a program or a command takes longer than the
work in it.

## What the client does

- It sends one request at a time, whatever the number of goroutines.
- It waits out the `KasFloodDelay` of the last answer before the next request.
- Where an answer names no pause, or `0`, it waits two seconds. The same holds after a fault and after the login, which
  never name one.
- It repeats a call that got `flood_protection` up to three times, after two, four and six more seconds. After that the
  call fails with the fault.

A call that waits stops when its context ends.

## What this costs

The first call of a program takes the login, two seconds, and the call itself. Every further call costs at least the
pause before it. KAS decides how long that is, so no number here would hold.

Every kascli command is a program run of its own. It logs in and waits two seconds even for `kascli get domains`.

## Many changes

Use one client, so that one login and one sequence of pauses serve all calls. Read a zone once with `DNS.List` and
compare in memory instead of asking for single records. Give the context enough time: twenty changes with a pause of two
seconds need more than forty seconds. The default `--timeout` of kascli is 90 seconds per command.

## Two programs, one account

A `Client` knows only its own pause. If Terraform, external-dns and a script work on one account at the same time, some
of their calls come too early and get `flood_protection`. The three repetitions cover a short overlap. For more than
that, run the jobs one after the other.
