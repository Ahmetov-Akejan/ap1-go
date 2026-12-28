
# Week 02 - Modeling a Catalog in Go

This project demonstrates structs, slices, maps, methods,
interfaces and error handling in Go.

The catalog uses a slice to store books in insertion order.
It uses a map to find books quickly by their ID.
The map stores the position of each book instead of a copy,
so the data stays consistent.

## Run

```bash
go run .
```
