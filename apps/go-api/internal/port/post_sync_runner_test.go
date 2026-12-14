package port

import (
	"context"
	"testing"
)

func TestSyncFailedMarqueLeContexte(t *testing.T) {
	ctx := context.Background()
	if SyncFailed(ctx) {
		t.Fatal("un contexte ordinaire n'est pas une sync échouée")
	}
	if !SyncFailed(WithSyncFailed(ctx)) {
		t.Fatal("WithSyncFailed doit marquer le contexte")
	}
}
