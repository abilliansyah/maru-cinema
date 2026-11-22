package domain

import "errors"

// ErrAlreadyInWatchlist is returned when adding a film the user already saved.
// Defined in domain to enforce the core rule: at most one watchlist entry per (user, film) pair.
var ErrAlreadyInWatchlist = errors.New("film already in watchlist")

// ErrNotInWatchlist is returned when removing a film that is not saved.
var ErrNotInWatchlist = errors.New("film not in watchlist")
