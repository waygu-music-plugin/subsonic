package subsonic

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/plugintest"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

type restoreAccountHost struct {
	*plugintest.Host
	posted chan func()
}

func (h restoreAccountHost) Post(fn func()) { h.posted <- fn }

// A failed reconnect clears the loading screen so the server settings can be opened again.
func TestFailedReconnectLeavesConnectionScreen(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `<subsonic-response status="failed" version="1.16.1"><error code="40" message="Invalid credentials"/></subsonic-response>`)
	}))
	defer server.Close()
	host := restoreAccountHost{plugintest.NewHost(NavidromeID), make(chan func(), 4)}
	adapter := NewAdapter(host, backend.ProfileNavidrome, nil)
	adapter.runtime.SetConfig(connectionConfig{Address: server.URL, Username: "test", PassHash: "invalid"})
	adapter.state.setConnecting(adapter.state.Generation(), true)
	adapter.home.refreshConnection()
	tt := ui.NewTester(adapter.home.mainWindow, 1200, 800)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	adapter.connectOnActivation(pluginapi.Activation{Context: ctx}, nil)
	select {
	case publish := <-host.posted:
		publish()
	case <-ctx.Done():
		t.Fatal("failed reconnect left the window waiting for the server")
	}
	tt.Frame()
	if _, ok := tt.Find("打开设置并连接"); !ok {
		t.Fatal("server settings are unavailable after a failed reconnect")
	}
}

// Disconnecting used to leave a password in memory that the next activation could reuse.
func TestSubsonicDisconnectForgetsInMemoryPassword(t *testing.T) {
	state := NewState()
	state.SetConfig(backend.Config{Address: "http://127.0.0.1:4444", Username: "listener", Password: "fixture"})
	if err := state.Disconnect(t.Context()); err != nil {
		t.Fatal(err)
	}
	config := state.Config()
	if config.Valid() || config.Address != "http://127.0.0.1:4444" || config.Username != "listener" {
		t.Fatal("disconnect must prevent automatic reconnection and retain the editable server details")
	}
}

// Each Subsonic entry point reconnects at startup using its own pre-plugin credential file.
func TestSubsonicRestoresLegacyProfileCredentials(t *testing.T) {
	t.Setenv("MYGO_ENV", "development")
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	defer mygo.App.SetPath(mygo.PathUserData, "")
	registrations := Platforms()
	passwords := make(map[string]string, len(registrations))
	allowPlaylists := make(map[string]chan struct{}, len(registrations))
	for _, entry := range registrations {
		username := string(entry.ID)
		password := "fixture-for-" + username
		passwords[username] = password
		allowPlaylists[username] = make(chan struct{})
		data, err := json.Marshal(map[string]string{"password": password})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, username+"-credentials"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		query := req.URL.Query()
		password, found := passwords[query.Get("u")]
		salt := query.Get("s")
		token := fmt.Sprintf("%x", md5.Sum([]byte(password+salt)))
		if !found || salt == "" || query.Get("t") != token {
			io.WriteString(w, `<subsonic-response status="failed" version="1.16.1"><error code="40" message="Invalid credentials"/></subsonic-response>`)
			return
		}
		if req.URL.Path == "/rest/getPlaylists.view" {
			select {
			case <-allowPlaylists[query.Get("u")]:
			case <-req.Context().Done():
				return
			}
		}
		io.WriteString(w, `<subsonic-response status="ok" version="1.16.1"><scanStatus count="1"/><searchResult3/><albumList2/><album id="test-album" name="Restart album"/><playlists><playlist id="test-playlist" name="Restart playlist"/></playlists><starred2/></subsonic-response>`)
	}))
	defer server.Close()

	for _, registration := range registrations {
		t.Run(string(registration.ID), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			connected := make(chan struct{}, 1)
			host := restoreAccountHost{plugintest.NewHost(registration.ID), make(chan func(), 8)}
			var lifecycle pluginapi.Lifecycle
			store := plugintest.NewSettings(platformPreferences{
				Config:        connectionConfig{Address: server.URL, Username: string(registration.ID)},
				TranscodeMode: transcodeAlways, TranscodeBitrate: 192,
			}, func() { connected <- struct{}{} })
			adapter := registration.Start(pluginapi.Startup{
				Host: host, Settings: store,
				RegisterWindow:    func(pluginapi.WindowID, pluginapi.Window) {},
				RegisterMenu:      func(pluginapi.MenuID, func() *mygo.Menu) {},
				RegisterLifecycle: func(hooks pluginapi.Lifecycle) { lifecycle = hooks },
			}).(*Adapter)
			if !adapter.Configured() {
				t.Fatal("entry point did not restore its saved account")
			}
			lifecycle.Activate(ctx, nil)
			tt := ui.NewTester(adapter.home.mainWindow, 1200, 800)
			lifecycle.Ready(pluginapi.Activation{Context: ctx, ColdStart: true})
			select {
			case <-connected:
				if !adapter.state.Connected() {
					t.Fatal("entry point persisted an account without establishing a connection")
				}
			case <-ctx.Done():
				t.Fatalf("entry point did not reconnect to its saved account: %v", adapter.state.Error())
			}
			select {
			case publish := <-host.posted:
				publish()
				tt.Frame()
			case <-ctx.Done():
				t.Fatal("startup did not publish the connection")
			}
			close(allowPlaylists[string(registration.ID)])
			for !tt.HasText("Restart playlist") {
				select {
				case publish := <-host.posted:
					publish()
					tt.Frame()
				case <-ctx.Done():
					t.Fatal("startup did not display the saved account's playlists")
				}
			}
			if err := tt.Click("专辑"); err != nil {
				t.Fatal(err)
			}
			id := backend.RegisterMeta(registration.ID, "test-album", "album", "Restart album", "")
			adapter.state.Catalog().AlbumsPager().Land(0, []pluginapi.Playlist{{ID: id, Name: "Restart album"}}, 1)
			tt.Frame()
			if err := tt.Click("Restart album"); err != nil || adapter.home.Route().ID != id {
				t.Fatalf("cannot open the album after startup: %v", err)
			}
			if client := adapter.state.Client(); client == nil || client.TranscodeMode() != "always" || client.MaxBitRate() != 192 {
				t.Fatal("reconnecting did not apply the saved transcode policy to the client")
			}
			adapter.runtime.SetTranscode(transcodeSettings{Mode: transcodeNative, Bitrate: 128})
			var saved platformPreferences
			if err := store.Load(&saved); err != nil {
				t.Fatal(err)
			}
			if saved.Config.Username != string(registration.ID) || saved.TranscodeMode != transcodeNative || saved.TranscodeBitrate != 128 {
				t.Fatalf("changing policy did not save within the profile: %+v", saved)
			}
		})
	}
}
