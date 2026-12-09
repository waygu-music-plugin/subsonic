package subsonic

import (
	"context"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) disconnect() {
	h.connectionGen++
	gen, ctx := h.connectionGen, h.scope
	h.connectionOpen.Set(false)
	h.connectionBusy, h.connectionError = false, ""
	h.refreshConnectionForm()
	if h.runtime != nil {
		go func() {
			err := h.runtime.Disconnect(context.Background())
			h.postResult(ctx, func() {
				defer h.refreshConnectionForm()
				defer h.refreshConnection()
				if gen != h.connectionGen {
					return
				}
				if err != nil {
					h.connectionError = err.Error()
				}
				h.ResetNavigation(Route{Page: PageLibrary})
				h.host.Invalidate()
			})
		}()
	}
}

func (h *Home) openConnection() {
	if h == nil || h.state == nil || h.runtime == nil {
		return
	}
	if h.connectionBusy && h.runtime != nil {
		_ = h.runtime.Cancel(context.Background())
	}
	cfg := h.runtime.Config()
	h.connectionGen++
	h.formAddress = cfg.Address
	h.formUser = cfg.Username
	h.formInsecure = cfg.HTTPS
	h.formPassword = ""
	h.connectionError, h.connectionBusy = "", false
	h.refreshConnectionForm()
	h.connectionOpen.Set(true)
	h.host.OpenSettings()
}

func (h *Home) submitConnection() {
	defer h.refreshConnectionForm()
	if h.connectionBusy {
		return
	}
	address := strings.TrimSpace(h.formAddress)
	user := strings.TrimSpace(h.formUser)
	if address == "" || user == "" {
		h.connectionError = "请填写服务器地址和用户名"
		return
	}
	cfg := h.runtime.Config()
	cfg.Address = backend.NormalizeAddress(address, false)
	cfg.Username = user
	cfg.HTTPS = h.formInsecure // used for InsecureSkipVerify
	if h.formPassword != "" {
		cfg.PassHash = h.formPassword
	}
	if cfg.Address == "" || cfg.Username == "" || cfg.PassHash == "" {
		h.connectionError = "请填写完整的连接信息和密码"
		return
	}
	h.connectionBusy, h.connectionError = true, ""
	if h.runtime == nil {
		h.connectionBusy = false
		h.connectionError = "平台未初始化"
		return
	}
	h.connectionGen++
	gen, ctx := h.connectionGen, h.scope
	go func() {
		err := h.runtime.Connect(ctx, cfg)
		h.postResult(ctx, func() {
			defer h.refreshConnectionForm()
			defer h.refreshConnection()
			if gen != h.connectionGen {
				return
			}
			h.connectionBusy = false
			if err != nil {
				h.connectionError = err.Error()
				return
			}
			h.formPassword = ""
			h.connectionOpen.Set(false)
			h.host.Invalidate()
		})
	}()
}

func (h *Home) connectionDialog() {
	prof := h.state.Profile()
	key := string(prof.ID) + "-connection"
	ui.DialogBase(h.connectionOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, .35)))
		panel.Key(key).Style(s.Width(380), s.Padding(24), s.Radius(18), s.Gap(14),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 60, Spread: -12, Color: s.RGBA(0, 0, 0, .4)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Enter(s.Scale(.94)), s.Exit(s.Scale(.96)))
		ui.Text("连接 "+prof.Name+" 服务器").Style(s.FontSize(17), s.FontWeight(700))
		ui.Text(prof.Description).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.Margin(-8, 0, 0, 0))
		address, user, password := ui.NewSignal(h.formAddress), ui.NewSignal(h.formUser), ui.NewSignal(h.formPassword)
		insecure := ui.NewSignal(h.formInsecure)
		submit := func() {
			h.formAddress, h.formUser, h.formPassword = address.Get(), user.Get(), password.Get()
			h.formInsecure = insecure.Get()
			h.submitConnection()
		}
		field := func(key, label, hint string, value *ui.Signal[string], secret bool) {
			ui.Column().Key(key).Style(s.Gap(5)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				in := ui.TextInput(value).Placeholder(hint).Password(secret).OnSubmit(submit)
				in.Element.Style(s.FontSize(14)).Label(label)
				if key == "address" {
					in.AutoFocus()
				}
			})
		}
		field("address", "服务器地址", prof.DefaultHint, address, false)
		field("user", "用户名", prof.Name+" 账号用户名", user, false)
		field("password", "密码", prof.Name+" 账号密码", password, true)

		ui.Checkbox(insecure, "允许自签名证书（跳过 TLS 验证）").Key(key + "-insecure")

		ui.Show(func() bool { return h.connectionForm.Get().err != "" }, func() {
			ui.Text(func() string { return h.connectionForm.Get().err }).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
		})
		ui.Row().Style(s.Gap(10), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			busy := func() bool { return h.connectionForm.Get().busy }
			actionPill(key+"-cancel", nil, "取消", false).AccessDisabled(busy).OnClick(func() { h.connectionOpen.Set(false) })
			ui.DynamicOn(busy, func(working bool) {
				label := "连接"
				if working {
					label = "正在连接…"
				}
				actionPill(key+"-confirm", iconServer, label, true).AccessDisabled(busy).OnClick(submit)
			})
		})
	})
}

func (h *Home) connectionPage() {
	prof := h.state.Profile()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
		ui.Text("连接 "+prof.Name+" 服务器").Style(s.FontSize(20), s.FontWeight(700))
		ui.Text(prof.Description).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("直接串流原始音质（FLAC、MP3、AAC、OGG 等），支持歌词与封面").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		if err := h.state.Error(); err != nil {
			ui.Text(err.Error()).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
		}
		actionPill("open-"+string(prof.ID)+"-settings", iconServer, "打开设置并连接", true).OnClick(func() {
			h.host.OpenSettings()
		})
	})
}
