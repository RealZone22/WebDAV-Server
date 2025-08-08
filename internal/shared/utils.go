package shared

import (
	"github.com/rs/zerolog"
)

var Logger = zerolog.Logger{}

type Version struct {
	Dev     bool   `json:"dev"`
	Version string `json:"version"`
}
