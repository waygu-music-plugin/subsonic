package subsonic

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) RequestNewPlaylist(tracks []pluginapi.Track) {
	h.name, h.rename, h.delete = "", nil, nil
	h.deleteOpen.Set(false)
	h.nameOpen.Set(true)
	h.addTracks = append([]pluginapi.Track(nil), tracks...)
}

func (h *Home) RequestRename(pl pluginapi.Playlist) {
	h.name, h.rename, h.delete = pl.Name, &pl, nil
	h.deleteOpen.Set(false)
	h.nameOpen.Set(true)
}

func (h *Home) RequestDelete(pl pluginapi.Playlist) {
	h.delete = &pl
	h.deleteOpen.Set(true)
}

func (h *Home) RequestAddTracks(pl pluginapi.Playlist, tracks []pluginapi.Track) {
	if h == nil || h.state == nil {
		return
	}
	provider := h.state.Provider()
	if provider == nil {
		return
	}
	ctx, generation := h.scope, h.state.Generation()
	go func() {
		err := provider.AddToPlaylist(ctx, pl, tracks)
		if err == nil && generation == h.state.Generation() {
			_ = h.state.RefreshPlaylists(ctx)
		}
		if h.host != nil {
			h.postResult(ctx, func() {
				defer h.publishPlaylists()
				if generation != h.state.Generation() {
					return
				}
				if err != nil {
					h.host.Toast("添加到歌单失败")
				} else {
					// An empty pager has no page to reload until the list is recreated.
					delete(h.state.Catalog().Lists, pl.ID)
					h.host.Toast("已添加到歌单")
				}
			})
		}
	}()
}

func (h *Home) RequestRemoveTrack(pl pluginapi.Playlist, tr pluginapi.Track) {
	if h == nil || h.state == nil {
		return
	}
	provider := h.state.Provider()
	if provider == nil {
		return
	}
	ctx, generation := h.scope, h.state.Generation()
	go func() {
		err := provider.RemoveFromPlaylist(ctx, pl, []pluginapi.Track{tr})
		if h.host != nil {
			h.postResult(ctx, func() {
				defer h.publishPlaylists()
				if generation != h.state.Generation() {
					return
				}
				if err != nil {
					h.host.Toast("移除失败")
				} else {
					h.host.Toast("已从歌单移除")
					if l, ok := h.state.Catalog().Lists[pl.ID]; ok {
						l.Refresh()
					}
					h.host.Invalidate()
				}
			})
		}
	}()
}

func (h *Home) submitName() {
	name := strings.TrimSpace(h.name)
	if name == "" || h.state == nil {
		return
	}
	provider := h.state.Provider()
	if provider == nil {
		return
	}
	ctx, generation := h.scope, h.state.Generation()

	if h.rename != nil {
		pl := *h.rename
		h.nameOpen.Set(false)
		h.rename = nil
		go func() {
			err := provider.RenamePlaylist(ctx, pl, name)
			if err == nil && generation == h.state.Generation() {
				_ = h.state.RefreshPlaylists(ctx)
			}
			if h.host != nil {
				h.postResult(ctx, func() {
					defer h.publishPlaylists()
					if generation != h.state.Generation() {
						return
					}
					if err != nil {
						h.host.Toast("重命名失败")
					} else {
						h.host.Toast("已重命名")
					}
				})
			}
		}()
		return
	}

	tracks := append([]pluginapi.Track(nil), h.addTracks...)
	h.nameOpen.Set(false)
	go func() {
		pl, err := provider.CreatePlaylist(ctx, name)
		if err == nil && generation == h.state.Generation() {
			_ = h.state.RefreshPlaylists(ctx)
		}
		if h.host != nil {
			h.postResult(ctx, func() {
				defer h.publishPlaylists()
				if generation != h.state.Generation() {
					return
				}
				if err != nil {
					h.host.Toast("创建歌单失败")
					return
				}
				h.host.Toast("已创建歌单")
				if len(tracks) > 0 {
					h.RequestAddTracks(pl, tracks)
				}
				h.navigate(Route{Page: PagePlaylist, ID: pl.ID})
			})
		}
	}()
}

func (h *Home) confirmDelete() {
	if h.delete == nil || h.state == nil {
		return
	}
	pl := *h.delete
	h.delete = nil
	h.deleteOpen.Set(false)
	provider := h.state.Provider()
	if provider == nil {
		return
	}
	ctx, generation := h.scope, h.state.Generation()
	go func() {
		err := provider.DeletePlaylist(ctx, pl)
		if err == nil && generation == h.state.Generation() {
			_ = h.state.RefreshPlaylists(ctx)
		}
		if h.host != nil {
			h.postResult(ctx, func() {
				defer h.publishPlaylists()
				if generation != h.state.Generation() {
					return
				}
				if err != nil {
					h.host.Toast("删除歌单失败")
				} else {
					h.host.Toast("已删除歌单")
					if h.route.ID == pl.ID {
						h.Open(Route{Page: PageLibrary})
						h.navigate(h.route)
					}
				}
			})
		}
	}()
}

func (h *Home) dialogs() {
	frame := func(backdrop, panel ui.Element, key string, gap float32) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, .35)))
		panel.Key(key).Style(s.Width(360), s.Padding(24), s.Radius(18), s.Gap(gap),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	ui.DialogBase(h.nameOpen, func(backdrop, panel ui.Element) {
		frame(backdrop, panel, "subsonic-playlist-name", 14)
		title := "新建歌单"
		if h.rename != nil {
			title = "重命名歌单"
		}
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(700))
		name := ui.NewSignal(h.name)
		submit := func() { h.name = name.Get(); h.submitName() }
		input := ui.TextInput(name).Placeholder("歌单名称").OnSubmit(submit)
		input.Element.Key("subsonic-playlist-name-input").Label("歌单名称").Style(s.FontSize(14)).AutoFocus()
		ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
			ui.Button("取消").Key("subsonic-playlist-name-cancel").OnClick(func() { h.nameOpen.Set(false) })
			ui.PrimaryButton("确定").Key("subsonic-playlist-name-ok").
				AccessDisabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(submit)
		})
	})
	ui.DialogBase(h.deleteOpen, func(backdrop, panel ui.Element) {
		if h.delete == nil {
			return
		}
		frame(backdrop, panel, "subsonic-playlist-delete", 12)
		ui.Text("删除歌单").Style(s.FontSize(17), s.FontWeight(700))
		ui.Text("确定删除歌单“"+h.delete.Name+"”吗？删除后无法恢复。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
			ui.Button("取消").Key("subsonic-delete-cancel").OnClick(func() { h.delete = nil; h.deleteOpen.Set(false) })
			ui.PrimaryButton("删除").Key("subsonic-delete-ok").OnClick(h.confirmDelete)
		})
	})
}
