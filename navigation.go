package subsonic

import (
	"fmt"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) sidebar() {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	h.searchField("搜索歌曲、专辑、歌手", func(query string) {
		if query = strings.TrimSpace(query); query != "" {
			h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
		}
	})

	prof := h.state.Profile()
	ui.ScrollView().Key(string(prof.ID)+"-nav").TrackScroll(h.navScroll).Style(s.Grow(1), s.Margin(0, -6), s.Padding(0, 6), s.Gap(4)).Children(func() {
		ui.Dynamic(func() {
			status := h.connectionView.Get()
			if status.connecting {
				h.sidebarLoading()
			} else if !status.connected {
				h.navItem(iconServer, "连接 "+prof.Name, Route{Page: PageLibrary})
			} else {
				h.navItem(iconNote, "音乐库", Route{Page: PageLibrary})
				h.navItem(iconAlbum, "专辑", Route{Page: PageAlbums})
				h.navItem(iconUser, "歌手", Route{Page: PageArtists})
				h.navItem(iconHeart, "我喜欢", Route{Page: PagePlaylist, ID: backend.FavoritesID})
				h.navItem(iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
				h.navItem(iconFolder, "文件夹", Route{Page: PageFolders})
			}

			ui.DynamicOn(h.navigation.Get, func(nav navigationView) {
				switch nav.route.Page {
				case PageSearch, PageSearchAlbums, PageSearchArtists:
					h.navItem(iconSearch, "搜索结果", nav.route)
				}
			})

			if status.connected {
				playlistHeader(func() { h.RequestNewPlaylist(nil) })
				ui.For(h.playlistView.Get, func(pl pluginapi.Playlist) int64 { return pl.ID }, func(pl pluginapi.Playlist) {
					r := Route{Page: PagePlaylist, ID: pl.ID}
					h.playlistItem(fmt.Sprintf("%s-playlist-%d", prof.ID, pl.ID), pl, func() bool { return h.navigation.Get().route == r }, func(m *ui.Menu) {
						h.playlistMenu(m, pl)
					}, func() {
						h.navigate(r)
					})
				})
			}
		})
	})

	ui.DynamicOn(h.connectionView.Get, func(view connectionStatus) {
		cfg := toConnectionConfig(h.state.Config())
		username, status := cfg.Username, "未连接"
		if view.connecting {
			if username == "" {
				username = prof.Name
			}
			status = "正在连接…"
		}
		if username == "" {
			username = prof.Name + "（未连接）"
		}
		if view.connected {
			if username == prof.Name+"（未连接）" {
				username = prof.Name
			}
			status = "已连接"
			if info := h.state.Client().ServerInfo(); info != nil && info.ServerVersion != "" {
				status = info.Type + " " + info.ServerVersion
			}
		} else if view.errorText != "" {
			status = "连接失败"
		}

		actions := h.accountActions()
		h.accountRow(username, status, actions)
	})
}

func (h *Home) sidebarLoading() {
	for i, w := range []float32{56, 44, 36, 36, 52} {
		ui.Row().Key(fmt.Sprintf("subsonic-nav-loading-%d", i)).Style(s.Height(34), s.Padding(0, 10, 0, 10), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(16), s.Height(16), s.Radius(4), s.Background(s.Palette.SurfaceHover))

			ui.Box().Style(s.Width(w), s.Height(12), s.Radius(4), s.Background(s.Palette.SurfaceHover))
		})
	}
}

func (h *Home) accountActions() []AccountAction {
	openSettings := func() {
		if h.host != nil {
			h.host.OpenSettings()
		}
	}
	settings := AccountAction{Icon: iconSettings, Label: "设置…", Shortcut: "Ctrl+,", Action: openSettings}
	prof := h.state.Profile()
	name := prof.Name
	if name == "" {
		name = "Subsonic"
	}
	if h.state.Connecting() {
		return []AccountAction{settings}
	}
	if h.state.Connected() {
		return []AccountAction{
			settings,
			{Icon: iconReload, Label: "重新连接…", Separator: true, Action: func() { h.openConnection() }},
			{Icon: iconSignOut, Label: "断开" + name, Danger: true, Action: func() { h.disconnect() }},
		}
	}
	return []AccountAction{
		settings,
		{Icon: iconReload, Label: "连接 " + name + "…", Separator: true, Action: func() { h.openConnection() }},
	}
}
