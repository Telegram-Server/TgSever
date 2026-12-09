package tdesktop

import (
	"net/netip"
	"time"

	"github.com/iamxvbaba/td/tg"

	"telesrv/internal/links"
)

// DCAddress 是写进 DCOptions 的一个对外地址。
type DCAddress struct {
	IP   string
	Port int
}

// BuildConfig 构造 help.getConfig 返回的 tg.Config，含自建 DC 的 DCOptions。
//
// addrs 按顺序全部写成本 DC 的 DCOption：第一个是本 server 的公布地址，其余是
// 同一 DC 的备用地址（主备切换、迁移机房）。客户端收到后整表替换本地的地址表，
// 连不上一个就换下一个，所以每个可能接手的 server 都必须出现在这里。
//
// 字段值取 Telegram 常见默认；TDesktop 联调阶段按客户端实际需要微调
// （记录于 docs/compatibility-matrix.md）。
func BuildConfig(dc int, addrs []DCAddress, now time.Time, publicBaseURL, updateBaseURL string) *tg.Config {
	meURLPrefix := links.NormalizeBaseURL(publicBaseURL) + "/"
	config := &tg.Config{
		Date:                 int(now.Unix()),
		Expires:              int(now.Add(time.Hour).Unix()),
		TestMode:             false,
		ThisDC:               dc,
		DCOptions:            buildDCOptions(dc, addrs),
		ChatSizeMax:          200,
		MegagroupSizeMax:     200000,
		ForwardedCountMax:    100,
		OnlineUpdatePeriodMs: 120000,
		OfflineBlurTimeoutMs: 5000,
		OfflineIdleTimeoutMs: 30000,
		OnlineCloudTimeoutMs: 300000,
		NotifyCloudDelayMs:   30000,
		NotifyDefaultDelayMs: 1500,
		PushChatPeriodMs:     60000,
		PushChatLimit:        2,
		EditTimeLimit:        172800,
		// 官方现行 revoke 三元组：无时限 + 允许撤回对方发来的私聊消息。
		// TDesktop 的私聊 "Also delete for X" 复选框要求
		// revoke_pm_inbox=true 且 revoke_pm_time_limit=0x7FFFFFFF，
		// 否则双向删除 UI 永不出现。
		RevokeTimeLimit:      2147483647,
		RevokePmTimeLimit:    2147483647,
		RevokePmInbox:        true,
		RatingEDecay:         2419200,
		StickersRecentLimit:  200,
		CallReceiveTimeoutMs: 20000,
		CallRingTimeoutMs:    90000,
		CallConnectTimeoutMs: 30000,
		CallPacketTimeoutMs:  10000,
		MeURLPrefix:          meURLPrefix,
		CaptionLengthMax:     1024,
		MessageLengthMax:     4096,
		WebfileDCID:          dc,
	}
	config.SetGifSearchUsername("gif")
	config.SetReactionsDefault(&tg.ReactionEmoji{Emoticon: DefaultReactionEmoticon})
	if updateBaseURL != "" {
		config.SetAutoupdateURLPrefix(links.NormalizeBaseURL(updateBaseURL))
	}
	return config
}

func buildDCOptions(dc int, addrs []DCAddress) []tg.DCOption {
	options := make([]tg.DCOption, 0, len(addrs))
	seen := make(map[DCAddress]struct{}, len(addrs))
	for _, a := range addrs {
		// 地址在加载配置时已校验。这里再解析一次只为得出线上的 ipv6 标志，并把
		// IPv4-mapped 地址写成规范形式；同一地址只写一次（备用地址可能与主地址重复）。
		ip := a.IP
		addr, err := netip.ParseAddr(ip)
		if err == nil {
			addr = addr.Unmap()
			ip = addr.String()
		}
		key := DCAddress{IP: ip, Port: a.Port}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		options = append(options, tg.DCOption{
			Ipv6:      addr.Is6(),
			ID:        dc,
			IPAddress: ip,
			Port:      a.Port,
		})
	}
	return options
}
