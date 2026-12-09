package subsonic

import (
	"context"
	"reflect"

	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

type Home struct {
	navigation     *ui.Signal[navigationView]
	connectionView *ui.Signal[connectionStatus]
	connectionForm *ui.Signal[connectionFormStatus]
	playlistView   *ui.Signal[[]pluginapi.Playlist]

	nowPlayingViewOpen *ui.Signal[bool]
	edgeRevision       *ui.Signal[uint64]
	favoriteView       *ui.Signal[uint64]
	state              *State
	scope              context.Context
	host               Host
	runtime            *RuntimeAdapter
	route              Route
	history            []Route
	forward            []Route

	laidOutRoute            Route
	trackScroll, cardScroll *ui.ScrollState

	underTop, underBottom bool
	rowBars               barState
	playbackView

	searchInput ui.Element

	formAddress     string
	formUser        string
	formPassword    string
	formInsecure    bool
	connectionOpen  *ui.Signal[bool]
	connectionBusy  bool
	connectionError string
	connectionGen   uint64
	accountOpen     *ui.Signal[bool]
	search          string
	navScroll       *ui.ScrollState

	nameOpen   *ui.Signal[bool]
	deleteOpen *ui.Signal[bool]
	name       string
	rename     *pluginapi.Playlist
	delete     *pluginapi.Playlist
	addTracks  []pluginapi.Track
	addList    *List

	folderID        string
	folderPageData  backend.FolderPage
	folderLoading   bool
	catalogSortView *ui.Signal[uint64]
	folderRevision  *ui.Signal[uint64]
	folderError     string
	folderHistory   []string
	folderScroll    *ui.ScrollState
	folderListState *ui.ScrollState
	folderCrumbs    []folderCrumb
}

type folderCrumb struct {
	ID   string
	Name string
}

func NewHome(state *State, host Host, runtimes ...*RuntimeAdapter) *Home {
	var runtime *RuntimeAdapter
	if len(runtimes) > 0 {
		runtime = runtimes[0]
	}
	if runtime == nil {
		runtime = NewRuntime(state, nil)
	}
	h := &Home{
		state:   state,
		scope:   context.Background(),
		host:    host,
		runtime: runtime,
		route:   Route{Page: PageLibrary},
	}
	h.connectionOpen, h.accountOpen, h.nameOpen, h.deleteOpen = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	h.navigation = ui.NewSignal(navigationView{route: h.route})
	h.connectionView = ui.NewSignal(connectionStatus{})
	h.connectionForm = ui.NewSignal(connectionFormStatus{})
	h.playlistView = ui.NewSignalFunc([]pluginapi.Playlist(nil), func(a, b []pluginapi.Playlist) bool { return reflect.DeepEqual(a, b) })
	h.folderListState = ui.NewScrollState()
	h.refreshConnection()
	h.queueAt = -1
	if host != nil {
		h.settings = host.Presentation()
		h.npPane = h.lyricsPaneChosen()
	}
	if state != nil {
		cfg := toConnectionConfig(state.Config())
		h.formAddress = cfg.Address
		h.formUser = cfg.Username
		h.formInsecure = cfg.HTTPS
	}
	h.navScroll, h.folderScroll = ui.NewScrollState(), ui.NewScrollState()
	return h
}

func (h *Home) State() *State { return h.state }

func (h *Home) Route() Route { return h.route }

func (h *Home) CanBack() bool    { return h != nil && len(h.history) > 0 }
func (h *Home) CanForward() bool { return h != nil && len(h.forward) > 0 }

func (h *Home) ResetNavigation(route Route) {
	if h == nil {
		return
	}
	if route.Page == "" {
		route.Page = PageLibrary
	}
	h.history, h.forward = nil, nil
	h.openRoute(route)
	h.resetPageLayout()
	h.refreshConnection()
}

func (h *Home) SearchText() *string {
	if h == nil {
		return nil
	}
	return &h.search
}

func (h *Home) Open(route Route) {
	if h == nil {
		return
	}
	if route.Page == "" {
		route.Page = PageLibrary
	}
	if route == h.route {
		return
	}
	h.history = append(h.history, h.route)
	h.forward = nil
	h.openRoute(route)
}

func (h *Home) openRoute(route Route) {
	h.route = route
	if route.Page == PageFolders && h.state != nil && h.state.Connected() {
		h.loadFolder(route.Query)
	}
	h.navigation.Set(navigationView{h.route, h.CanBack(), h.CanForward()})
}

func (h *Home) Back() {
	if h == nil || len(h.history) == 0 {
		return
	}
	n := len(h.history) - 1
	route := h.history[n]
	h.history = h.history[:n]
	h.forward = append(h.forward, h.route)
	h.openRoute(route)
}

func (h *Home) Forward() {
	if h == nil || len(h.forward) == 0 {
		return
	}
	n := len(h.forward) - 1
	route := h.forward[n]
	h.forward = h.forward[:n]
	h.history = append(h.history, h.route)
	h.openRoute(route)
}

func (h *Home) CloseTransient() {
	if h == nil {
		return
	}
	h.accountOpen.Set(false)
	h.closePlaybackView()
	h.connectionGen++
	h.connectionOpen.Set(false)
	h.connectionBusy, h.connectionError = false, ""
	h.refreshConnectionForm()
	h.nameOpen.Set(false)
	h.deleteOpen.Set(false)
}

func (h *Home) navigate(route Route) {
	h.Open(route)
	h.setNowPlaying(false)
	h.host.Invalidate()
}

func (h *Home) content() {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	type scene struct {
		route                 Route
		connected, connecting bool
	}
	ui.DynamicOn(func() scene {
		status := h.connectionView.Get()
		return scene{h.navigation.Get().route, status.connected, status.connecting}
	}, func(current scene) {
		if h.laidOutRoute != current.route {
			h.resetPageLayout()
		}
		switch {
		case current.connecting:
			h.connectionLoading()
		case !current.connected:
			h.connectionPage()
		default:
			h.renderPage(current.route)
		}
	})
	h.dialogs()
}

func (h *Home) catalogSortChanges() *ui.Signal[uint64] {
	if h.catalogSortView == nil {
		h.catalogSortView = ui.NewSignal(uint64(0))
	}
	return h.catalogSortView
}

func (h *Home) renderPage(route Route) {
	switch route.Page {
	case PageAlbums, PageArtists:
		ui.DynamicOn(h.catalogSortChanges().Get, func(uint64) { h.cardsPage() })
	case PageSearch, PageSearchAlbums, PageSearchArtists:
		h.cardsPage()
	case PageFolders:
		h.folderPage()
	default:
		h.listPage()
	}
}

func (h *Home) connectionLoading() {
	switch h.route.Page {
	case PageSearch:
		h.platformSearchSkeleton()
	case PageSearchAlbums, PageSearchArtists, PageAlbums, PageArtists:
		h.platformCardsSkeleton(h.cardSkeletonView())
	default:
		h.platformTrackSkeleton(TrackView{})
	}
}

func (h *Home) RequestFavorite(tr pluginapi.Track, liked bool) {
	if h.state == nil || h.state.LikeBusy(tr.ID) {
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.SetFavorite(ctx, &tr, liked)
		if h.host != nil {
			h.postResult(ctx, func() {
				if h.state.Generation() != gen {
					return
				}
				if err != nil {
					h.host.Toast("操作失败，请稍后再试")
				}
				// Refresh favorites list so "我喜欢" updates in real time
				if cat := h.state.Catalog(); cat != nil {
					if favList := cat.Lists[backend.FavoritesID]; favList != nil {
						favList.Refresh()
					}
				}
				h.favoriteChanged()
				h.host.Invalidate()
			})
		}
	}()
}

func (h *Home) cardSkeletonView() CardView {
	return CardView{
		HeaderSkeleton: h.cardsHeaderSkeleton,
	}
}

func (h *Home) RecordStarted(tr pluginapi.Track) {
	if h == nil || h.state == nil {
		return
	}
	if cat := h.state.Catalog(); cat != nil && cat.Recent != nil {
		cat.Recent.Add(tr)
		if l := cat.Lists[backend.RecentID]; l != nil {
			l.Refresh()
		}
	}
}

func (h *Home) RemoveRecent(id int64) {
	if h == nil || h.state == nil {
		return
	}
	if cat := h.state.Catalog(); cat != nil {
		cat.RemoveRecent(id)
	}
	if h.host != nil {
		h.host.Invalidate()
	}
}

func (h *Home) ClearRecent() {
	if h == nil || h.state == nil {
		return
	}
	if cat := h.state.Catalog(); cat != nil {
		cat.ClearRecent()
	}
	if h.host != nil {
		h.host.Invalidate()
	}
}

// postResult applies a background result only to the view that started it.
func (h *Home) postResult(ctx context.Context, fn func()) {
	if h.host == nil {
		return
	}
	h.host.Post(func() {
		if ctx.Err() == nil {
			fn()
		}
	})
}

func (h *Home) nowPlayingSignal() *ui.Signal[bool] {
	if h.nowPlayingViewOpen == nil {
		h.nowPlayingViewOpen = ui.NewSignal(h.nowPlaying)
	}
	return h.nowPlayingViewOpen
}

func (h *Home) setNowPlaying(open bool) {
	h.nowPlaying = open
	h.nowPlayingSignal().Set(open)
}
func (h *Home) edgeSignal() *ui.Signal[uint64] {
	if h.edgeRevision == nil {
		h.edgeRevision = ui.NewSignal(uint64(0))
	}
	return h.edgeRevision
}

func (h *Home) setEdges(top, bottom bool) {
	if h.underTop == top && h.underBottom == bottom {
		return
	}
	h.underTop, h.underBottom = top, bottom
	revision := h.edgeSignal()
	revision.Set(revision.Peek() + 1)
}

type navigationView struct {
	route         Route
	back, forward bool
}

type connectionStatus struct {
	connected, connecting bool
	username, errorText   string
}

type connectionFormStatus struct {
	busy bool
	err  string
}

func (h *Home) refreshConnectionForm() {
	if h.connectionForm != nil {
		h.connectionForm.Set(connectionFormStatus{h.connectionBusy, h.connectionError})
	}
}

func (h *Home) refreshConnection() {
	if h.state == nil || h.connectionView == nil {
		return
	}
	state := connectionStatus{connected: h.state.Connected(), connecting: h.state.Connecting(), username: h.state.Config().Username}
	if err := h.state.Error(); err != nil {
		state.errorText = err.Error()
	}
	h.connectionView.Set(state)
	h.publishPlaylists()
}

func (h *Home) publishPlaylists() {
	if h.playlistView != nil && h.state != nil {
		h.playlistView.Set(h.state.Playlists())
	}
}
