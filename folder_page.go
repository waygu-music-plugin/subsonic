package subsonic

import (
	"fmt"
	"math/rand/v2"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) folderChanges() *ui.Signal[uint64] {
	if h.folderRevision == nil {
		h.folderRevision = ui.NewSignal(uint64(0))
	}
	return h.folderRevision
}

func (h *Home) loadFolder(id string) {
	if h.state == nil || !h.state.Connected() {
		return
	}
	client := h.state.Client()
	if client == nil {
		return
	}
	h.folderID = id
	h.folderLoading = true
	h.folderError = ""
	changes := h.folderChanges()
	request := ui.Untrack(changes.Get) + 1
	changes.Set(request)
	gen, ctx := h.state.Generation(), h.scope

	go func() {
		page, err := client.FolderPage(ctx, id)
		if h.host != nil {
			h.postResult(ctx, func() {
				if gen != h.state.Generation() || h.folderID != id || ui.Untrack(changes.Get) != request {
					return
				}
				h.folderLoading = false
				if err != nil {
					h.folderError = err.Error()
				} else {
					h.folderPageData = page
					h.updateFolderCrumbs(page)
				}
				changes.Set(request + 1)
			})
		}
	}()
}

func (h *Home) openFolder(id, name string) {
	h.Open(Route{Page: PageFolders, Query: id})
}

func (h *Home) updateFolderCrumbs(page backend.FolderPage) {
	if page.ID == "" {
		h.folderCrumbs = []folderCrumb{{ID: "", Name: "文件夹"}}
		return
	}
	for i, c := range h.folderCrumbs {
		if c.ID == page.ID {
			h.folderCrumbs = h.folderCrumbs[:i+1]
			if page.Name != "" {
				h.folderCrumbs[i].Name = page.Name
			}
			return
		}
	}
	if len(h.folderCrumbs) == 0 {
		h.folderCrumbs = []folderCrumb{{ID: "", Name: "文件夹"}}
	}
	name := page.Name
	if name == "" {
		name = "目录"
	}
	h.folderCrumbs = append(h.folderCrumbs, folderCrumb{ID: page.ID, Name: name})
}

func folderTile(size, radius, icon float32) ui.Element {

	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(iconFolder).Style(s.Width(icon), s.Height(icon), s.TextColor(s.Palette.Accent))
	})
}

func (h *Home) folderCrumbBar() {
	crumbs := h.folderCrumbs
	if len(crumbs) == 0 {
		crumbs = []folderCrumb{{ID: "", Name: "文件夹"}}
	}
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {

		for i, crumb := range crumbs {
			if i > 0 {
				ui.Text("›").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
			idx := i
			cr := crumb
			b := ui.ButtonBase().Key(fmt.Sprintf("subsonic-folder-crumb-%d-%s", idx, cr.ID)).FocusRing(false).Label(cr.Name).Style(s.Shrink(1), s.MinWidth(0))
			color := s.Palette.Accent

			b.Style(s.Hover(s.TextColor(s.Palette.Text)))
			b.Children(func() {
				ui.Text(cr.Name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(color), s.SingleLine(true))
			})
			b.OnClick(func() {
				h.Open(Route{Page: PageFolders, Query: cr.ID})
			})
		}
	})
}

func (h *Home) folderHeaderSkeleton() {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 12, 26, 12)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(12, 1.3).Style(s.Width(120))
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
			})
		})
	})
}

func (h *Home) folderHeader(page backend.FolderPage) {
	name := strings.TrimSpace(page.Name)
	if name == "" {
		name = "文件夹"
	}
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 12, 26, 12)).Children(func() {
		folderTile(212, 14, 72).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.18)}))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			h.folderCrumbBar()
			ui.Text(name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{"Subsonic"}
			if n := len(page.Folders); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 个文件夹", n))
			}
			if n := len(page.Tracks); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 首", n))
			}
			if len(page.Folders) == 0 && len(page.Tracks) == 0 {
				meta = append(meta, "空文件夹")
			}
			ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				if len(page.Tracks) > 0 {
					actionPill("subsonic-folder-play", iconPlay, "播放", true).OnClick(func() {
						if player := h.host.Player(); player != nil {
							player.PlayQueue(page.Tracks, 0)
						}
					})
					actionPill("subsonic-folder-shuffle", iconShuffle, "随机播放", false).OnClick(func() {
						if player := h.host.Player(); player != nil {
							player.PlayQueue(shuffleTracks(page.Tracks), 0)
						}
					})
				}
				if page.ParentID != "" || h.folderID != "" {
					actionPill("subsonic-folder-back", nil, "返回上级", false).OnClick(func() {
						h.Open(Route{Page: PageFolders, Query: page.ParentID})
					})
				}
			})
		})
	})
}

func (h *Home) folderRow(folder backend.FolderNode) {
	row := ui.ButtonBase().Key("subsonic-folder-row-"+folder.ID).Style(s.Height(54), s.Padding(0, 12, 0, 12), s.Gap(14), s.Radius(10), s.Align(s.Center)).FocusRing(false).Label(folder.Name)

	row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.05))))
	row.OnClick(func() {
		h.openFolder(folder.ID, folder.Name)
	})
	row.Children(func() {
		ui.Box().Style(s.Width(26))
		folderTile(38, 6, 18)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(folder.Name).Style(s.FontSize(14), s.FontWeight(500), s.SingleLine(true))
			note := "子文件夹"
			if folder.ItemCount > 0 {
				note = fmt.Sprintf("%d 项", folder.ItemCount)
			}
			ui.Text(note).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Text("›").Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted), s.Margin(0, 8, 0, 0))
	})
}

func (h *Home) folderPage() {
	ui.DynamicOn(h.folderChanges().Get, func(uint64) { h.folderContents() })
}

func (h *Home) folderContents() {
	if h.folderLoading {
		h.platformTrackSkeleton(TrackView{
			ShowAlbum:      true,
			HeaderSkeleton: h.folderHeaderSkeleton,
		})
		return
	}

	if h.folderError != "" {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
			ui.Text("加载目录失败").Style(s.FontSize(17), s.FontWeight(700))
			ui.Text(h.folderError).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			actionPill("subsonic-folder-retry", iconReload, "重试", true).OnClick(func() {
				h.loadFolder(h.folderID)
			})
		})
		return
	}

	page := h.folderPageData
	tracks := page.Tracks
	view := TrackView{
		ShowAlbum: true,
		OnPlay: func(at int) {
			if p := h.host.Player(); p != nil {
				p.PlayQueue(tracks, at)
			}
		},
		Liked:    h.state.Liked,
		Favorite: h.RequestFavorite,
		Menu:     h.trackMenu,
	}

	rows := 1 + len(page.Folders) + len(page.Tracks)
	h.pageList("subsonic-folder-"+h.folderID, h.folderListState, rows, func(i int) {
		if i == 0 {
			h.folderHeader(page)
			return
		}
		i--
		if i < len(page.Folders) {
			folder := page.Folders[i]
			h.folderRow(folder)
			return
		}
		i -= len(page.Folders)
		tr := &tracks[i]

		h.trackRow(i, tr, view)
	})
}

func shuffleTracks(tracks []pluginapi.Track) []pluginapi.Track {
	out := append([]pluginapi.Track(nil), tracks...)
	for i := len(out) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		out[i], out[j] = out[j], out[i]
	}
	return out
}
