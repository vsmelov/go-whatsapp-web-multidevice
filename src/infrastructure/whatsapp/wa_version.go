package whatsapp

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
)

var waVersionOnce sync.Once

// refreshWAVersion fetches the current WhatsApp Web client version and sets it
// for all whatsmeow clients, so the server does not reject a stale built-in
// version with 405 "Client outdated". On failure the built-in version is kept.
func refreshWAVersion(ctx context.Context) {
	waVersionOnce.Do(func() {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		ver, err := whatsmeow.GetLatestVersion(cctx, http.DefaultClient)
		if err != nil || ver == nil {
			logrus.Warnf("WA version: could not fetch latest (%v); using built-in %s", err, store.GetWAVersion().ProtoAppVersion())
			return
		}
		store.SetWAVersion(*ver)
		logrus.Infof("WA version: set to %s", ver.ProtoAppVersion())
	})
}
