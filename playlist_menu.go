package subsonic

import (
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) playlistMenu(m *ui.Menu, pl pluginapi.Playlist) {
	m.Item("重命名…").OnClick(func() {
		h.RequestRename(pl)
	})
	m.Separator()
	m.Item("删除歌单…").OnClick(func() {
		h.RequestDelete(pl)
	})
}

func (h *Home) trackMenu(m *ui.Menu, tr *pluginapi.Track, pid int64) {
	if tr == nil {
		return
	}
	m.Item("复制歌名").OnClick(func() {
		h.host.CopyText(tr.Name)
	})
	m.Item("复制歌名和歌手").OnClick(func() {
		h.host.CopyText(tr.Name + " - " + tr.ArtistNames())
	})
	if h.state == nil || !h.state.Connected() {
		return
	}
	m.Separator()
	m.Submenu("添加到歌单", func(sub *ui.Menu) {
		sub.Item("新建歌单…").OnClick(func() {
			h.RequestNewPlaylist([]pluginapi.Track{*tr})
		})
		for _, pl := range h.state.Playlists() {

			if pl.ID != pid {
				sub.Item(pl.Name).OnClick(func() {
					h.RequestAddTracks(pl, []pluginapi.Track{*tr})
				})
			}
		}
	})
	if pid == 0 && h.route.Page == PagePlaylist {
		pid = h.route.ID
	}
	if pid == backend.RecentID && h.route.Page == PagePlaylist {
		m.Item("从最近播放中移除").OnClick(func() {
			h.RemoveRecent(tr.ID)
		})
	}
	if pid != 0 && h.route.Page == PagePlaylist && h.route.ID == pid {
		var currentPl *pluginapi.Playlist
		for _, pl := range h.state.Playlists() {
			if pl.ID == pid {
				currentPl = &pl
				break
			}
		}
		if currentPl != nil {
			m.Item("从歌单中移除").OnClick(func() {
				h.RequestRemoveTrack(*currentPl, *tr)
			})
		}
	}
}
