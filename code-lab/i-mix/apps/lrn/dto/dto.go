// Package dto has what the phone sends and what it gets back.
package dto

type Since struct {
	Since int64 `query:"since"`
}

type Ok struct {
	Ok bool `json:"ok"`
}
