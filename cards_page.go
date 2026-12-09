package subsonic

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) cardsHeader(title string, total int) {
	ui.Column().Style(s.Gap(4), s.Margin(0, 0, 18, 0)).Children(func() {
		ui.Text(title).Style(s.FontSize(30), s.FontWeight(700), s.LetterSpacing(-0.6))
		if total >= 0 {
			ui.Textf("共 %d 个", total).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (h *Home) cardsHeaderSkeleton() {
	ui.Column().Style(s.Gap(4), s.Margin(0, 0, 18, 0)).Children(func() {
		textBone(30, 1.2).Style(s.Width(s.Percent(32)))
		textBone(13, 1.3).Style(s.Width(52))
	})
}

func (h *Home) findCardMeta(id int64) (string, string) {
	if h == nil || h.state == nil {
		return "album", ""
	}
	if meta, ok := backend.LookupMeta(id); ok && meta.Ref != "" {
		return meta.Kind, meta.Ref
	}
	catalog := h.state.Catalog()
	if meta, ok := catalog.Meta[id]; ok && meta.Ref != "" {
		return meta.Kind, meta.Ref
	}
	// Fallback check through loaded card pagers
	for _, p := range []*paging.Pager[pluginapi.Playlist]{catalog.SearchAlbums, catalog.SearchArtists, catalog.Albums, catalog.Artists} {
		if p != nil {
			for i := 0; i < p.Len(); i++ {
				if pl := p.Peek(i); pl != nil && pl.ID == id {
					catalog.Meta[id] = *pl
					return pl.Kind, pl.Ref
				}
			}
		}
	}
	return "album", ""
}

func (h *Home) openCard(id int64) {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	kind, ref := h.findCardMeta(id)
	h.navigate(Route{Page: PagePlaylist, ID: id, Kind: kind, Query: ref})
}

func (h *Home) playCard(id int64) {
	if h == nil || h.state == nil || h.host == nil {
		return
	}
	catalog := h.state.Catalog()
	kind, ref := h.findCardMeta(id)
	l := catalog.ListForRoute(id, kind, ref)
	if l == nil || l.Pages == nil {
		return
	}
	l.Pages.When(0, func(ok bool) {
		if ok {
			PlayList(h.host.Player(), l, 0)
		}
	})
}

func (h *Home) cardsPage() {
	catalog := h.state.Catalog()
	switch h.route.Page {
	case PageSearch, PageSearchAlbums, PageSearchArtists:
		if catalog.SearchList == nil || catalog.SearchList.Spec.Query != h.route.Query {
			if err := catalog.Search(h.route.Query); err != nil {
				h.centered("搜索暂不可用", nil)
				return
			}
		}
	}
	switch h.route.Page {
	case PageSearch:
		list := catalog.SearchList
		h.renderSearch(SearchResults{
			Query:   h.route.Query,
			Songs:   list.Pages,
			Albums:  catalog.SearchAlbums,
			Artists: catalog.SearchArtists,
		}, SearchView{
			Play: func(i int) {
				PlayList(h.host.Player(), list, i)
			},
			PlayCard:  h.playCard,
			TrackMenu: h.trackMenu,
			Liked:     h.state.Liked,
			Favorite:  h.RequestFavorite,
			OpenList:  h.openCard,
			OpenCards: func(kind string) {
				page := PageSearchArtists
				if kind == "albums" {
					page = PageSearchAlbums
				}
				h.navigate(Route{Page: page, Query: h.route.Query})
			},
		})

	case PageSearchAlbums:
		cards := catalog.SearchAlbums
		h.renderCards(cards, CardView{
			Title:          "专辑 · “" + h.route.Query + "”",
			Count:          cardsTotal(cards),
			OnOpen:         h.openCard,
			OnPlay:         h.playCard,
			Header:         func() { h.cardsHeader("专辑 · “"+h.route.Query+"”", cardsTotal(cards)) },
			HeaderSkeleton: h.cardsHeaderSkeleton,
		})

	case PageSearchArtists:
		cards := catalog.SearchArtists
		h.renderCards(cards, CardView{
			Title:          "歌手 · “" + h.route.Query + "”",
			Count:          cardsTotal(cards),
			OnOpen:         h.openCard,
			OnPlay:         h.playCard,
			Round:          true,
			Header:         func() { h.cardsHeader("歌手 · “"+h.route.Query+"”", cardsTotal(cards)) },
			HeaderSkeleton: h.cardsHeaderSkeleton,
		})

	case PageAlbums:
		cards := catalog.AlbumsPager()
		h.renderCards(cards, CardView{
			Title:   "专辑",
			Count:   cardsTotal(cards),
			OnOpen:  h.openCard,
			OnPlay:  h.playCard,
			Sort:    albumSortChoices(),
			Current: catalog.AlbumSort,
			OnSort: func(sort string) {
				catalog.SetAlbumSort(sort)
				h.catalogSortChanges().Update(func(n uint64) uint64 { return n + 1 })
			},
			Header:         func() { h.cardsHeader("专辑", cardsTotal(cards)) },
			HeaderSkeleton: h.cardsHeaderSkeleton,
		})

	case PageArtists:
		cards := catalog.ArtistsPager()
		h.renderCards(cards, CardView{
			Title:          "歌手",
			Count:          cardsTotal(cards),
			OnOpen:         h.openCard,
			OnPlay:         h.playCard,
			Round:          true,
			Header:         func() { h.cardsHeader("歌手", cardsTotal(cards)) },
			HeaderSkeleton: h.cardsHeaderSkeleton,
		})
	}
}

func cardsTotal(p *paging.Pager[pluginapi.Playlist]) int {
	if p == nil {
		return 0
	}
	return p.Total()
}

func albumSortChoices() []SortChoice {
	return []SortChoice{
		{Label: "最新", Value: "newest"},
		{Label: "最常播放", Value: "frequent"},
		{Label: "最近播放", Value: "recent"},
		{Label: "专辑名称", Value: "alphabeticalByName"},
		{Label: "歌手名称", Value: "alphabeticalByArtist"},
		{Label: "年份", Value: "byYear"},
		{Label: "收藏", Value: "starred"},
		{Label: "随机", Value: "random"},
	}
}
