package subsonic

import (
	"fmt"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/desktop"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/artwork"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
	"time"
)

func (h *Home) renderCards(p *paging.Pager[pluginapi.Playlist], view CardView) {
	if p == nil {
		h.centered("没有找到相关内容", nil)
		return
	}
	p.At(0)
	c := ui.Current()
	top, bottom := h.insets()
	header := func() {
		if view.Header != nil {
			view.Header()
			return
		}
		ui.Column().Style(style.Gap(4), style.Margin(0, 0, 18, 0)).Children(func() {
			ui.Text(view.Title).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.6))
			if view.Sub != "" {
				ui.Text(view.Sub).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(h.pal.muted), style.LetterSpacing(0.4))
			}
			if view.Count > 0 {
				ui.Textf("共 %d 个", view.Count).Style(style.FontSize(13), style.TextColor(h.pal.muted))
			}
		})
	}
	ui.DynamicOn(p.ViewStatus, func(status paging.ViewStatus) {
		switch {
		case status.Failed || status.Total == 0:
			ui.Column().Style(style.Grow(1), style.Padding(top+pageGap, pagePad, bottom+48, pagePad)).Children(func() {
				header()
				h.cardSort(view)
				if status.Failed {
					h.centered("加载失败，请稍后重试", func() { p.Retry(); p.At(0) })
				} else {
					h.centered("没有找到相关内容", nil)
				}
			})
		case status.Total < 0:
			h.platformCardsSkeleton(view)
		default:
			const gap = 20
			innerWidth := func() float32 {
				return c.Size().Get().Width - sidebarWidth - 2*pagePad - 1
			}
			columns := func() int { return max(2, int((innerWidth()+gap)/(168+gap))) }
			ui.DynamicOn(columns, func(cols int) {
				// Give the card a definite width during measurement so its
				// square cover and text are measured against the same track.
				cellWidth := func() float32 { return max(0, (innerWidth()-float32(cols-1)*gap)/float32(cols)) }
				total := status.Total
				last := (total + cols - 1) / cols
				indices := make([]int, last+1)
				for i := range indices {
					indices[i] = i
				}
				list := ui.List(indices, func(i int) int { return i }, func(row int, _ ui.ListRow) {
					if row == 0 {
						ui.Column().Children(func() {
							header()
							h.cardSort(view)
						})
						return
					}
					start := (row - 1) * cols
					end := min(start+cols, total)
					grid := ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.GapX(gap))
					if row < last {
						grid.Style(style.Margin(0, 0, 28, 0))
					}
					grid.Children(func() {
						for i := start; i < end; i++ {
							updated := p.WatchPage(i)
							ui.Box().Key(i).Style(style.Width(cellWidth)).Children(func() {
								ui.DynamicOn(updated, func(uint64) {
									pl := p.Peek(i)
									if pl == nil {
										h.platformCardSkeleton(pageShimmer(), i, view.Meta)
										return
									}
									h.mountLibraryCard(*pl, view)
								})
							})
						}
					})
					if row == last {
					}
				}).Style(style.Grow(1), style.Padding(top+pageGap, pagePad, bottom+48, pagePad)).
					ScrollbarInsets(style.Pad(top, 0, bottom, 0))
				list.TrackScroll(h.cardScroll)
				h.followScrollEdges(h.cardScroll)
			})
		}
	})
}

func (h *Home) mountLibraryCard(pl pluginapi.Playlist, view CardView) {
	open := func() {
		if view.OnOpen != nil {
			view.OnOpen(pl.ID)
		}
	}
	var play func()
	if view.OnPlay != nil {
		play = func() { view.OnPlay(pl.ID) }
	}
	switch {
	case view.Round:
		h.roundCard(&pl).OnClick(open)
	default:
		h.coverCard(pl.Name, pl.Cover(), pl.PlayCount, pl.UpdateFreq, play).OnClick(open)
	}
}

func (h *Home) liftCard(box ui.Element, hovered func() bool) {
	shade := h.pal.cardShade
	y := ui.AnimateTo(func() float32 {
		if hovered() {
			return -3
		}
		return 0
	}, ui.Snappy)
	box.Style(style.Y(y.Get), style.Shadow(func() style.BoxShadow {
		if hovered() {
			return style.BoxShadow{Y: 12, Blur: 28, Spread: -6, Color: shade}
		}
		return style.BoxShadow{Y: 2, Blur: 8, Spread: -2, Color: shade}
	}))
}

// roundCard is an artist's photo, round over their name, opening their page.
func (h *Home) roundCard(pl *pluginapi.Playlist) ui.Element {
	p := h.pal
	hovered := ui.NewSignal(false)
	b := ui.ButtonBase().Style(style.Direction(style.Vertical), style.Gap(10), style.Align(style.Stretch)).
		FocusRing(false).Label(pl.Name).OnHover(func(on bool) { hovered.Set(on) })
	b.Children(func() {
		art := ui.Box().Style(style.AspectRatio(1), style.Radius(999))
		h.liftCard(art, hovered.Get)
		art.Children(func() {
			bitmap := pluginapi.ArtworkView(h.host, h.artworkURL(pl.Cover()), 400, art)
			fade := artwork.CoverFade(bitmap)
			art.Style(style.Align(style.Center), style.Justify(style.Center), style.Background(func() style.Color {
				if fade.Get() < 1 {
					return p.hover
				}
				return style.Transparent
			}))
			ui.Icon(iconNote).Style(style.Width(style.Percent(30)), style.Height(style.Percent(30)),
				style.TextColor(p.faint), style.Opacity(func() float32 { return 1 - fade.Get() }))
			artwork.CoverImage(bitmap, 999, fade)
		})
		ui.Text(pl.Name).Style(style.FontSize(13), style.FontWeight(500), style.SingleLine(true), style.AlignSelf(style.Center), style.TextAlign(style.Center))
	})
	return b
}

func (h *Home) cardSort(view CardView) {
	if len(view.Sort) == 0 {
		return
	}
	labels := make([]string, len(view.Sort))
	at := 0
	for i, option := range view.Sort {
		labels[i] = option.Label
		if option.Value == view.Current {
			at = i
		}
	}
	ui.Row().Style(style.Margin(-6, 0, 18, 0), style.Align(style.Center), style.Gap(10)).Children(func() {
		ui.Text("排序").Style(style.FontSize(12), style.TextColor(h.pal.muted))
		selected := ui.NewSignal(at)
		desktop.Segmented(selected, labels...).OnChange(func() {
			if view.OnSort != nil {
				view.OnSort(view.Sort[selected.Get()].Value)
			}
		})
	})
}

func searchPageLoading(p *paging.Pager[pluginapi.Playlist]) bool {
	return p != nil && p.ViewStatus().Total < 0 && !p.FailedAt(0)
}

func searchPageEmpty(p *paging.Pager[pluginapi.Playlist]) bool {
	return p == nil || p.FailedAt(0) || p.Total() >= 0 && p.ViewStatus().Total == 0
}

func (h *Home) renderSearch(s SearchResults, view SearchView) {
	if s.Songs == nil {
		h.centered("搜索尚未开始", nil)
		return
	}
	// Search keeps the song list as the primary virtual list. Album and artist
	// cards are rendered above it from their first loaded page, so the page
	// remains useful even when a result has thousands of songs.
	// A failed combined search still needs the song pager to show its retry.
	s.Songs.At(0)
	albums, artists := s.Albums, s.Artists
	if albums != nil {
		albums.At(0)
	}
	if artists != nil {
		artists.At(0)
	}
	ui.Dynamic(func() {
		if s.Songs.ViewStatus().Failed {
			h.centered("加载失败，请稍后重试", s.Songs.Retry)
			return
		}
		if s.Songs.ViewStatus().Total < 0 || searchPageLoading(albums) || searchPageLoading(artists) {
			h.platformSearchSkeleton()
			return
		}
		if s.Songs.Len() == 0 && searchPageEmpty(albums) && searchPageEmpty(artists) {
			h.centered("没有找到相关内容", nil)
			return
		}
		h.searchResults(s, view)
	})
}

func (h *Home) searchResults(s SearchResults, view SearchView) {
	albums, artists := s.Albums, s.Artists

	h.trackRowsProviderOptions(s.Songs.Len(), s.Songs, func(i int) {
		if view.Play != nil {
			view.Play(i)
		}
	}, true, trackRowsOptions{
		Menu:      view.TrackMenu,
		Liked:     view.Liked,
		Favorite:  view.Favorite,
		ShowAlbum: true,
	}, func() {
		h.heading("“"+s.Query+"”", "搜索")
		if albums != nil && albums.Len() > 0 {
			h.searchCardStrip("专辑", albums, view.OpenList, view.PlayCard, func() {
				if view.OpenCards != nil {
					view.OpenCards("albums")
				}
			})
		}
		if artists != nil && artists.Len() > 0 {
			h.searchCardStrip("歌手", artists, view.OpenList, view.PlayCard, func() {
				if view.OpenCards != nil {
					view.OpenCards("artists")
				}
			})
		}
		if s.Songs.Len() > 0 {
			h.section("歌曲")
		}
	})
}

func (h *Home) searchCardStrip(title string, p *paging.Pager[pluginapi.Playlist], open func(int64), play func(int64), all func()) {
	c := ui.Current()
	cols := h.columns(168)
	ui.Row().Style(style.Align(style.Center), style.Margin(34, 0, 14, 0)).Children(func() {
		ui.Text(title).Style(style.FontSize(19), style.FontWeight(700), style.LetterSpacing(-0.3), style.Grow(1))

		if p.Total() > cols {
			b := ui.ButtonBase().Key("search-all-"+title).Style(style.Padding(0, 8, 0, 8), style.Height(26), style.Radius(7), style.Align(style.Center)).FocusRing(false).Label("查看全部" + title)

			b.Style(style.Hover(style.Background(paletteFor(c.Theme()).hover)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true}))
			b.Children(func() {

				ui.Textf("全部 %d", p.Total()).Style(style.FontSize(12.5), style.FontWeight(500), style.TextColor(paletteFor(c.Theme()).muted))
			})

			b.OnClick(func() {
				if all != nil {
					all()
				}
			})
		}
	})
	ui.Row().Style(style.Gap(20)).Children(func() {

		for i := 0; i < min(cols, p.Len()); i++ {
			if pl := p.Peek(i); pl != nil {
				ui.Box().Key(fmt.Sprintf("search-%s-%d", title, pl.ID)).Style(style.Width(168)).Children(func() {
					h.coverCard(pl.Name, pl.Cover(), pl.PlayCount, pl.UpdateFreq, func() {
						if play != nil {
							play(pl.ID)
						}
					}).OnClick(func() {
						if open != nil {
							open(pl.ID)
						}
					})
				})
			}
		}
	})
}

func (h *Home) coverCard(name, cover string, playCount float64, sub string, play func()) ui.Element {
	return h.albumCard(name, sub, func() {
		h.coverFill(cover, 400, 10)
		if playCount > 0 {
			ui.Row().Style(style.Position(style.Absolute), style.Top(8), style.Right(8), style.Padding(2, 7), style.Radius(999), style.Gap(3), style.Align(style.Center), style.Background(style.RGBA(0, 0, 0, 0.35)), style.TextColor(style.RGB(255, 255, 255))).Children(func() {
				ui.Icon(iconHeadset).Style(style.Width(10), style.Height(10))
				ui.Text(plays(playCount)).Style(style.FontSize(10.5), style.FontWeight(600))
			})
		}
	}, play)
}

func (h *Home) albumCard(name, sub string, cover func(), play func()) ui.Element {
	hovered := ui.NewSignal(false)
	card := ui.ButtonBase().Style(style.Direction(style.Vertical), style.Gap(10), style.Align(style.Stretch), style.Justify(style.Start)).
		FocusRing(false).Label(name).OnHover(func(on bool) { hovered.Set(on) })
	card.Children(func() {
		art := ui.Box().Style(style.AspectRatio(1), style.Radius(10))
		h.liftCard(art, hovered.Get)
		art.Children(func() {
			cover()
			h.coverPlayButton(hovered.Get, play)
		})
		ui.Text(name).Style(style.FontSize(13), style.FontWeight(500), style.MaxLines(2), style.LineHeight(1.35))
		if sub != "" {
			ui.Text(sub).Style(style.FontSize(12), style.TextColor(h.pal.muted), style.SingleLine(true), style.Margin(-6, 0, 0, 0))
		}
	})
	return card
}

func (h *Home) coverFill(url string, px int, radius float32) {
	c := ui.Current()
	p := paletteFor(c.Theme())
	box := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0), style.Radius(radius))
	bitmap := pluginapi.ArtworkView(h.host, h.artworkURL(url), px, box)
	fade := artwork.CoverFade(bitmap)
	box.Style(style.Background(func() style.Color {
		if fade.Get() < 1 {
			return p.hover
		}
		return style.Transparent
	}))
	box.Children(func() { artwork.CoverImage(bitmap, radius, fade) })
}

func (h *Home) coverPlayButton(shown func() bool, play func()) {
	if play == nil {
		return
	}
	c := ui.Current()
	b := ui.ButtonBase().Key("play").Style(style.Position(style.Absolute), style.Bottom(10), style.Right(10), style.Width(38), style.Height(38), style.Radius(999), style.Align(style.Center), style.Justify(style.Center), style.Background(paletteFor(c.Theme()).accent), style.TextColor(style.RGB(255, 255, 255)), style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 12, Color: style.RGBA(0, 0, 0, 0.3)})).
		Label("播放").FocusRing(false).OnClick(play)
	hovered := ui.NewSignal(false)
	b.OnHover(func(on bool) { hovered.Set(on) })
	y := ui.AnimateTo(func() float32 {
		if shown() || hovered.Get() {
			return 0
		}
		return 6
	}, ui.Snappy)
	scale := ui.AnimateTo(func() float32 {
		switch {
		case hovered.Get():
			return 1.08
		case shown():
			return 1
		default:
			return 0.8
		}
	}, ui.Snappy)
	opacity := ui.AnimateTo(func() float32 {
		if shown() || hovered.Get() {
			return 1
		}
		return 0
	}, ui.Snappy)
	b.Style(ui.LivePose(ui.AnimatedPose{Y: y, Scale: scale}), ui.LiveOpacity(opacity))
	b.Children(func() { ui.Icon(iconPlaySolid).Style(style.Width(15), style.Height(15), style.Margin(0, 0, 0, 2)) })
}
