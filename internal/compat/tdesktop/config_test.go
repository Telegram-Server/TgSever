package tdesktop

import (
	"testing"
	"time"

	"github.com/iamxvbaba/td/tg"
)

func TestBuildConfigIncludesDefaultReaction(t *testing.T) {
	config := BuildConfig(2, []DCAddress{{IP: "127.0.0.1", Port: 2398}}, time.Unix(1, 0), "https://telesrv.net", "https://updates.example.test/root/")
	reaction, ok := config.GetReactionsDefault()
	if !ok {
		t.Fatal("reactions_default is absent")
	}
	emoji, ok := reaction.(*tg.ReactionEmoji)
	if !ok || emoji.Emoticon != DefaultReactionEmoticon {
		t.Fatalf("reactions_default = %#v, want %q emoji", reaction, DefaultReactionEmoticon)
	}
	if got, ok := config.GetAutoupdateURLPrefix(); !ok || got != "https://updates.example.test/root" {
		t.Fatalf("autoupdate_url_prefix = %q, %v", got, ok)
	}
}

func TestBuildConfigAdvertisesCanonicalPrimaryDC(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want string
		ipv6 bool
	}{
		{name: "ipv4", ip: "192.0.2.10", want: "192.0.2.10"},
		{name: "ipv6", ip: "2001:0db8::1", want: "2001:db8::1", ipv6: true},
		{name: "mapped ipv4", ip: "::ffff:192.0.2.10", want: "192.0.2.10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := BuildConfig(2, []DCAddress{{IP: tt.ip, Port: 2398}}, time.Unix(1, 0), "https://telesrv.net", "")
			if len(config.DCOptions) != 1 {
				t.Fatalf("len(DCOptions) = %d, want 1", len(config.DCOptions))
			}
			option := config.DCOptions[0]
			if option.ID != 2 || option.IPAddress != tt.want || option.Port != 2398 || option.Ipv6 != tt.ipv6 {
				t.Fatalf("DCOptions[0] = %+v, want dc=2 ip=%q port=2398 ipv6=%v", option, tt.want, tt.ipv6)
			}
			if option.MediaOnly || option.CDN || option.TCPObfuscatedOnly || option.Static || option.ThisPortOnly {
				t.Fatalf("DCOptions[0] has unexpected restrictive flags: %+v", option)
			}
		})
	}
}

// 备用地址按顺序跟在主地址后面，都属于本 DC；重复的只写一次（IPv4-mapped 与普通 IPv4 视为同一地址）。
func TestBuildConfigAdvertisesEveryAddressOfTheDCInOrder(t *testing.T) {
	config := BuildConfig(2, []DCAddress{
		{IP: "192.0.2.10", Port: 2398},
		{IP: "198.51.100.20", Port: 2398},
		{IP: "2001:0db8::2", Port: 443},
		{IP: "::ffff:192.0.2.10", Port: 2398},
		{IP: "192.0.2.10", Port: 2399},
	}, time.Unix(1, 0), "https://telesrv.net", "")

	want := []tg.DCOption{
		{ID: 2, IPAddress: "192.0.2.10", Port: 2398},
		{ID: 2, IPAddress: "198.51.100.20", Port: 2398},
		{ID: 2, IPAddress: "2001:db8::2", Port: 443, Ipv6: true},
		{ID: 2, IPAddress: "192.0.2.10", Port: 2399},
	}
	if len(config.DCOptions) != len(want) {
		t.Fatalf("DCOptions = %+v, want %d entries", config.DCOptions, len(want))
	}
	for i, option := range config.DCOptions {
		if option.ID != want[i].ID || option.IPAddress != want[i].IPAddress || option.Port != want[i].Port || option.Ipv6 != want[i].Ipv6 {
			t.Fatalf("DCOptions[%d] = %+v, want %+v", i, option, want[i])
		}
		if option.MediaOnly || option.CDN || option.TCPObfuscatedOnly || option.Static || option.ThisPortOnly {
			t.Fatalf("DCOptions[%d] has unexpected restrictive flags: %+v", i, option)
		}
	}
}
