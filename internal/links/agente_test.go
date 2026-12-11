package links

import "testing"

// User-Agents reais, copiados de navegadores e robôs.
const (
	uaIPhone     = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"
	uaIPad       = "Mozilla/5.0 (iPad; CPU OS 16_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1"
	uaAndroid    = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
	uaTablet     = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	uaSamsung    = "Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36"
	uaCubot      = "Mozilla/5.0 (Linux; Android 11; CUBOT KINGKONG 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
	uaInstagram  = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Instagram 339.0.3.12.91"
	uaWindows    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	uaEdge       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0"
	uaMacFirefox = "Mozilla/5.0 (Macintosh; Intel Mac OS X 14.7; rv:133.0) Gecko/20100101 Firefox/133.0"
	uaMacSafari  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15"
	uaLinux      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	uaTV         = "Mozilla/5.0 (SMART-TV; LINUX; Tizen 6.0) AppleWebKit/537.36 (KHTML, like Gecko) 76.0.3809.146/6.0 TV Safari/537.36"
	uaWhatsApp   = "WhatsApp/2.23.20.0 A"
	uaTelegram   = "TelegramBot (like TwitterBot)"
	uaGoogle     = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	uaCurl       = "curl/8.9.1"
)

func TestClassificarDispositivo(t *testing.T) {
	casos := map[string]string{
		uaIPhone: "celular", uaAndroid: "celular", uaSamsung: "celular", uaCubot: "celular", uaInstagram: "celular",
		uaIPad: "tablet", uaTablet: "tablet",
		uaWindows: "computador", uaMacSafari: "computador", uaMacFirefox: "computador", uaLinux: "computador",
		uaTV: "outro", uaCurl: "outro", "": "outro",
	}
	for ua, esperado := range casos {
		if obtido := classificarDispositivo(ua); obtido != esperado {
			t.Errorf("%q: %q, esperado %q", ua, obtido, esperado)
		}
	}
}

func TestNavegador(t *testing.T) {
	casos := map[string]string{
		uaIPhone: "Safari", uaMacSafari: "Safari", uaIPad: "Safari",
		uaAndroid: "Chrome", uaWindows: "Chrome", uaLinux: "Chrome",
		uaEdge: "Edge", uaSamsung: "Samsung Internet", uaMacFirefox: "Firefox", uaInstagram: "Instagram",
		uaCurl: "outro", "": "outro",
	}
	for ua, esperado := range casos {
		if obtido := navegador(ua); obtido != esperado {
			t.Errorf("%q: %q, esperado %q", ua, obtido, esperado)
		}
	}
}

func TestEhBot(t *testing.T) {
	casos := map[string]bool{
		uaWhatsApp: true, uaTelegram: true, uaGoogle: true, uaCurl: true, "": true,
		uaIPhone: false, uaAndroid: false, uaCubot: false, uaWindows: false, uaInstagram: false, uaTV: false,
	}
	for ua, esperado := range casos {
		if obtido := ehBot(ua); obtido != esperado {
			t.Errorf("%q: %v, esperado %v", ua, obtido, esperado)
		}
	}
}
