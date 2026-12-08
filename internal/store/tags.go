package store

import (
	"context"
	"fmt"
)

// NextTagIDs reserves n tag ids (T00820 style). Tags are just ids: an id is
// bound once an object stores it in its unique tag_id column.
func (s *Store) NextTagIDs(ctx context.Context, n int) ([]string, error) {
	if n <= 0 {
		return nil, nil
	}
	last, err := takeCounter(ctx, s.db, "tag", 820, int64(n))
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, n)
	for i := int64(0); i < int64(n); i++ {
		codes = append(codes, fmt.Sprintf("T%05d", last-int64(n)+1+i))
	}
	return codes, nil
}
