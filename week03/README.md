# Practice Week 3 — Concurrency in Go

**Student:** Akejan Ahmetov  
**Group:** SE-2504

## Description

This program generates 1000 books and counts books published after 2000 using three different methods.

## Methods

- Sequential count
- Worker pool with channels
- Mutex-protected count

## Test 1 — Race-free execution

Command: `go run -race .`

sequential: 325
channels: 325 <nil>
mutex: 325
all equal: true

## Test 2 — Data race demonstration

Command: `go run -race . -mode=racy`

==================
WARNING: DATA RACE
Read at 0x00c0000b6158 by goroutine 9:
  main.countRacy.func1()
      D:/Programms/Rep/ap1-go/week03/main.go:30 +0x115
  main.countRacy.gowrap1()
      D:/Programms/Rep/ap1-go/week03/main.go:33 +0x57

Previous write at 0x00c0000b6158 by goroutine 8:
  main.countRacy.func1()
      D:/Programms/Rep/ap1-go/week03/main.go:30 +0x12a
  main.countRacy.gowrap1()
      D:/Programms/Rep/ap1-go/week03/main.go:33 +0x57

Goroutine 9 (running) created at:
  main.countRacy()
      D:/Programms/Rep/ap1-go/week03/main.go:25 +0xe4
  main.main()
      D:/Programms/Rep/ap1-go/week03/main.go:52 +0x179

Goroutine 8 (finished) created at:
  main.countRacy()
      D:/Programms/Rep/ap1-go/week03/main.go:25 +0xe4
  main.main()
      D:/Programms/Rep/ap1-go/week03/main.go:52 +0x179
==================
==================
WARNING: DATA RACE
Write at 0x00c0000b6158 by goroutine 9:
  main.countRacy.func1()
      D:/Programms/Rep/ap1-go/week03/main.go:30 +0x12a
  main.countRacy.gowrap1()
      D:/Programms/Rep/ap1-go/week03/main.go:33 +0x57

Previous write at 0x00c0000b6158 by goroutine 10:
      D:/Programms/Rep/ap1-go/week03/main.go:30 +0x12a
  main.countRacy.gowrap1()
      D:/Programms/Rep/ap1-go/week03/main.go:33 +0x57

Goroutine 9 (running) created at:
  main.countRacy()
  main.main()
      D:/Programms/Rep/ap1-go/week03/main.go:52 +0x179

Goroutine 10 (running) created at:
  main.countRacy()
      D:/Programms/Rep/ap1-go/week03/main.go:25 +0xe4
  main.main()
      D:/Programms/Rep/ap1-go/week03/main.go:52 +0x179
==================
racy: 305
Found 2 data race(s)
exit status 66

## Test 3 — Context cancellation

Command: `go run . -mode=cancel`

counted before stop: true
error: context canceled
all workers exited: true

## Explanation

The producer closes the jobs channel when it finishes sending books. The coordinator closes the results channel after all workers finish. The mutex protects the shared counter during the increment operation. Workers use context cancellation to stop processing when necessary.