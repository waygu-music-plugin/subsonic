package subsonic

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/desktop"

	backend "github.com/waygu-music-plugin/subsonic/internal/client"
)

func (h *Home) Settings() {
	c := ui.Current()
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	t := *c.Theme()
	c.Root().Style(s.Background(t.Background))
	prof := h.state.Profile()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 28, 32, 28), s.Gap(8)).Children(func() {
		ui.Text(prof.Name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(t.TextMuted), s.Margin(14, 4, 4, 4))
		ui.Column().Style(s.Radius(12), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border)).Dividers(s.Rule{Width: 1, Color: t.Border}).Children(func() {
			if switcher, ok := h.host.(desktop.PluginEntrySwitcher); ok && switcher.CanSwitchPluginEntry() {
				h.connectionType(switcher, prof)
			}
			var cfg connectionConfig
			if h.runtime != nil {
				cfg = h.runtime.Config()
			}
			ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
					name := "未连接"
					desc := "连接后可播放音乐库、专辑、歌手和歌单"
					if h.state.Connected() {
						name = cfg.Username
						if name == "" {
							name = prof.Name
						}
						serverDetail := cfg.Address
						if info := h.state.Client().ServerInfo(); info != nil && info.ServerVersion != "" {
							serverDetail += " · " + info.Type + " " + info.ServerVersion
						}
						desc = "已连接 · " + serverDetail
					}
					if err := h.state.Error(); err != nil {
						desc = "连接失败：" + err.Error()
					}
					ui.Text(name).Style(s.FontSize(13.5), s.FontWeight(500))
					ui.Text(desc).Style(s.FontSize(12), s.TextColor(t.TextMuted))
				})
				label := "连接…"
				if h.state.Connected() {
					label = "重新连接…"
				}
				actionPill(string(prof.ID)+"-connection-open", iconServer, label, true).OnClick(func() {
					h.openConnection()
				})
				if h.state.Connected() {
					actionPill(string(prof.ID)+"-disconnect", iconSignOut, "断开", false).OnClick(func() {
						h.disconnect()
					})
				}
			})
		})
		ui.Text("播放与码率").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(t.TextMuted), s.Margin(14, 4, 4, 4))
		ui.Column().Style(s.Radius(12), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border)).Dividers(s.Rule{Width: 1, Color: t.Border}).Children(func() {
			h.transcodeSettings(t)
		})
		h.desktopSettings()
	})
	h.connectionDialog()
}

func (h *Home) connectionType(switcher desktop.PluginEntrySwitcher, current backend.Profile) {
	profiles := []backend.Profile{backend.ProfileSubsonic, backend.ProfileNavidrome, backend.ProfileJellyfin, backend.ProfileGonic}
	labels := make([]string, len(profiles))
	for i, profile := range profiles {
		labels[i] = profile.Name
	}
	selected := ui.NewSignal(current.Name)
	ui.Row().Style(s.Padding(12, 16), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("连接类型").Style(s.Grow(1), s.FontSize(13.5), s.FontWeight(500))
		ui.Select(selected, labels).Key("connection-type").Label("连接类型").Style(s.Width(170)).OnChange(func() {
			for i, label := range labels {
				if selected.Get() == label && profiles[i].ID != current.ID {
					switcher.SwitchPluginEntry(string(profiles[i].ID))
					break
				}
			}
		})
	})
}

func (h *Home) transcodeSettings(t ui.Theme) {
	if h.runtime == nil {
		return
	}
	transcode := h.runtime.Transcode()
	mode, bitrate := ui.NewSignal(transcode.Mode), transcode.Bitrate
	ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text("播放码率").Style(s.FontSize(13.5), s.FontWeight(500))
			ui.Text("限制在线播放音质码率；服务端将按此限制转码").Style(s.FontSize(12), s.TextColor(t.TextMuted))
		})
		values := h.runtime.TranscodeBitrates()
		labels := make([]string, len(values))
		chosen := "无限制"
		for i, v := range values {
			labels[i] = "无限制"
			if v > 0 {
				labels[i] = fmt.Sprintf("%d kbps", v)
			}
			if v == bitrate {
				chosen = labels[i]
			}
		}
		choice := ui.NewSignal(chosen)
		ui.Select(choice, labels).Key("subsonic-transcode-bitrate").Label("播放码率").Style(s.Width(150)).AccessDisabled(func() bool { return mode.Get() == transcodeNative }).OnChange(func() {
			for i, label := range labels {
				if label == choice.Get() {
					h.runtime.SetTranscode(transcodeSettings{Mode: mode.Get(), Bitrate: values[i]})
					break
				}
			}
		})
	})
	ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text("转码策略").Style(s.FontSize(13.5), s.FontWeight(500))
			ui.Text("自动模式在遇到播放器不支持的音频格式时自动转码为 MP3").Style(s.FontSize(12), s.TextColor(t.TextMuted))
		})
		labels := []string{"自动转码", "仅原始格式", "始终转码"}
		chosen := labels[0]
		if mode.Get() == transcodeNative {
			chosen = labels[1]
		} else if mode.Get() == transcodeAlways {
			chosen = labels[2]
		}
		choice := ui.NewSignal(chosen)
		ui.Select(choice, labels).Key("subsonic-transcode-mode").Label("转码策略").Style(s.Width(150)).OnChange(func() {
			m := transcodeAuto
			if choice.Get() == labels[1] {
				m = transcodeNative
			} else if choice.Get() == labels[2] {
				m = transcodeAlways
			}
			mode.Set(m)
			h.runtime.SetTranscode(transcodeSettings{Mode: m, Bitrate: h.runtime.Transcode().Bitrate})
		})
	})
}
