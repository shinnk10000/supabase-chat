package supabaseclient

import "errors"

var (
	ErrSupabaseUnauthorized   = errors.New("supabase authentication failed")
	ErrSupabaseUnexpectedCode = errors.New("supabase unexpected status code")
)
