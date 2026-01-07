package domain

import (
	"errors"
	"fmt"
)

var (
	ErrWrongStatus        = errors.New("wrong status")
	ErrNotFoundOrNotOwned = fmt.Errorf("task not found or not owned by user")
)
