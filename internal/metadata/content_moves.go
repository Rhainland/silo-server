package metadata

import (
	"context"
	"sync"
)

type contentMovesKey struct{}

// ContentMoves collects the content IDs that metadata writes moved or merged
// items onto. A move commits on its own, so it is collected even when the
// write that made it fails later.
type ContentMoves struct {
	mu    sync.Mutex
	moves []contentMove
}

type contentMove struct{ from, to string }

// WithContentMoves returns a context whose metadata writes report the items
// they move. An item refresh uses it to announce the item under its new ID
// too: its scan, not only its metadata step, can move the item.
func WithContentMoves(ctx context.Context) (context.Context, *ContentMoves) {
	moves := &ContentMoves{}
	return context.WithValue(ctx, contentMovesKey{}, moves), moves
}

// recordContentMove tells ctx's collector, if it has one, that the item from
// now lives under to.
func recordContentMove(ctx context.Context, from, to string) {
	moves, _ := ctx.Value(contentMovesKey{}).(*ContentMoves)
	if moves == nil || from == "" || to == "" || from == to {
		return
	}
	moves.mu.Lock()
	defer moves.mu.Unlock()
	moves.moves = append(moves.moves, contentMove{from: from, to: to})
}

// IDs returns every content ID the item contentID has lived under since, in
// order: contentID first and its current ID last. One refresh can merge an
// item into another and then rename that one, even to an ID from earlier in
// the list.
func (m *ContentMoves) IDs(contentID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := []string{contentID}
	for _, move := range m.moves {
		if move.from == ids[len(ids)-1] {
			ids = append(ids, move.to)
		}
	}
	return ids
}

// Current returns the content ID the item contentID lives under now, which is
// contentID itself when nothing moved it.
func (m *ContentMoves) Current(contentID string) string {
	ids := m.IDs(contentID)
	return ids[len(ids)-1]
}
