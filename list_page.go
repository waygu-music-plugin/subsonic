package subsonic

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) listHeader(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		h.coverAtSize(l.Cover(), 212, 14).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.24)}))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Text(l.Name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{"Subsonic"}
			if l.Sub != "" {
				meta = append(meta, l.Sub)
			}
			if l.Pages.Total() >= 0 {
				meta = append(meta, fmt.Sprintf("%d 首", l.Pages.Total()))
			}
			if len(meta) > 0 {
				ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				actionPill("subsonic-list-play", iconPlay, "播放", true).OnClick(func() {
					PlayList(h.host.Player(), l, 0)
				})
				actionPill("subsonic-list-shuffle", iconShuffle, "随机播放", false).OnClick(func() {
					ShuffleList(h.scope, h.host.Player(), l, h.host.Post)
				})
				if l.Spec.Kind == ListAlbum {
					h.albumLikeButton(l)
				}
				if l.Spec.Kind == ListRecent || l.ID == backend.RecentID {
					actionPill("subsonic-list-clear-recent", iconTrash, "清空", false).OnClick(func() {
						h.ClearRecent()
					})
				}
			})
		})
	})
}

func (h *Home) listHeaderSkeleton(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
				if l != nil && l.Spec.Kind == ListAlbum {
					bone(18).Style(s.Width(96), s.Height(36))
				}
			})
		})
	})
}

func (h *Home) listPage() {
	catalog := h.state.Catalog()
	kind := h.route.Kind
	if kind == "" {
		if h.route.Page == "artist" {
			kind = "artist"
		} else if h.route.Page == "album" {
			kind = "album"
		}
	}
	l := catalog.ListForRoute(h.route.ID, kind, h.route.Query)
	if h.route.Page == PageLibrary {
		l = catalog.ListForRoute(backend.LibraryID, "library", "")
	}

	if l != nil && l.Pages != nil {
		h.renderTracks(l.Pages, TrackView{
			Title: l.Name, Sub: l.Kind, Cover: l.Cover(),
			OnPlay: func(i int) { PlayList(h.host.Player(), l, i) },
			Header: func() {
				h.listHeader(l)
			},
			HeaderSkeleton: func() {
				h.listHeaderSkeleton(l)
			},
			Menu:      h.trackMenu,
			Liked:     h.state.Liked,
			Favorite:  h.RequestFavorite,
			ShowAlbum: l.Spec.Kind != ListAlbum,
		})
	} else {
		h.platformTrackSkeleton(TrackView{
			HeaderSkeleton: func() {
				h.listHeaderSkeleton(nil)
			},
		})
	}
}

func (h *Home) albumLikeButton(l *List) {
	if l == nil {
		return
	}
	ref := l.Spec.Ref
	if ref == "" && l.ID != 0 {
		if meta, ok := backend.LookupMeta(l.ID); ok {
			ref = meta.Ref
		}
	}
	if ref == "" {
		return
	}

	liked := h.state.AlbumLiked(ref)
	busy := h.state.AlbumLikeBusy(ref)

	icon, label, color := iconHeart, "收藏", s.Palette.TextMuted
	if liked {
		icon, label, color = iconHeartFill, "已收藏", s.Hex("#e5484d")
	}

	b := ui.ButtonBase().Key("subsonic-album-like").Style(s.Height(36), s.Padding(0, 16, 0, 16), s.Gap(6), s.Radius(999), s.Align(s.Center)).Label(label)

	b.Style(s.Background(s.Palette.Text.Alpha(0.06)))

	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.12))))
	if busy {
		b.Disabled(true)
	}
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(color))
		ui.Text(label).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(s.Palette.Text), s.SingleLine(true))
	})
	b.OnClick(func() {
		want, ctx := !liked, h.scope
		go func() {
			err := h.state.SetAlbumFavorite(ctx, ref, want)
			h.postResult(ctx, func() {
				if err != nil {
					h.host.Toast("操作失败，请稍后再试")
					return
				}
				if catalog := h.state.catalog; catalog != nil && catalog.AlbumSort == "starred" {
					catalog.Albums = nil
				}
				if want {
					h.host.Toast("已收藏专辑")
				} else {
					h.host.Toast("已取消收藏")
				}
				h.host.Invalidate()
			})
		}()
	})
}
