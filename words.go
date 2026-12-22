package main

type language struct {
	router, provider, internet           string
	lost, spikes, usual, worst           string
	noReply, measuring, wifi, cable, vpn string
	texts                                map[Blame][]string
	homeWifi, homeCable                  []string
}

// verdict gives the answer in the first line and the advice in the others.
func (l language) verdict(b Blame, link string) []string {
	if b == Home || b == SlowHome {
		advice := l.homeWifi
		if link == "cable" {
			advice = l.homeCable
		}
		return append(append([]string{}, l.texts[b]...), advice...)
	}
	return l.texts[b]
}

var words = map[string]language{
	"en": {
		router: "your router", provider: "your provider", internet: "the internet",
		lost: "lost", spikes: "spikes", usual: "usual", worst: "worst",
		noReply: "does not answer pings", measuring: "Measuring, play or call as usual. Ctrl+C ends it.",
		wifi: "Wi-Fi", cable: "cable", vpn: "The connection goes through a VPN. Switch it off, otherwise the VPN is measured and not your line.",
		homeWifi: []string{
			"Go close to the router and measure again. If it is good there, the signal is too weak in your usual place.",
			"Use the 5 GHz network, or a network cable. A cable for one test shows for certain whether it is the Wi-Fi.",
		},
		homeCable: []string{
			"Try another network cable and another socket of the router.",
			"Look whether another device at home is uploading or downloading a lot, then restart the router.",
		},
		texts: map[Blame][]string{
			Fine:     {"No trouble while this was measured.", "If it lags only sometimes, run it again at that time: whoselag --seconds 600"},
			Home:     {"The trouble is at home, between this computer and the router. Your provider cannot help."},
			SlowHome: {"Your router always answers slowly. The trouble is at home."},
			Line: {"The trouble is between your router and your provider: modem, cable or line.",
				"Look whether someone at home is uploading. A full line gives the same picture.",
				"If not, restart the modem, and send this result to your provider."},
			SlowLine: {"The way from your router to your provider is always slow.",
				"This is normal for satellite and mobile internet. For cable or fibre, send this result to your provider."},
			Beyond: {"Your home and your line are fine. The trouble is further away.",
				"If it is so with every site and game, tell your provider. If only one game lags, it is that server."},
			SlowFar: {"Nothing is lost, but the other side is far away.", "Choose a server nearer to you."},
			Outside: {"Your home is fine. The trouble is behind your router.",
				"Your provider does not answer pings, so its part and the rest cannot be told apart.",
				"Look whether someone at home is uploading. If not, send this result to your provider."},
			Unknown: {"There is trouble, but your router does not answer pings.",
				"So home and line cannot be told apart. Measure once with a cable and once with Wi-Fi: if only Wi-Fi is bad, it is at home."},
			NoRouter:  {"Nothing answers, not even your router.", "Look at the Wi-Fi or the cable. Some firewalls also block all pings."},
			NoAnswer:  {"Your router answers, nothing behind it does.", "The internet is down, or something blocks pings. If sites open, it is the second."},
			TooLittle: {"That was too short to say anything.", "Let it run for at least ten seconds."},
		},
	},
	"tr": {
		router: "modemin", provider: "sağlayıcın", internet: "internet",
		lost: "kayıp", spikes: "takılma", usual: "normali", worst: "en kötüsü",
		noReply: "ping'e yanıt vermiyor", measuring: "Ölçüyor, her zamanki gibi oyna ya da konuş. Ctrl+C bitirir.",
		wifi: "Wi-Fi", cable: "kablo", vpn: "Bağlantı bir VPN'den geçiyor. Onu kapat, yoksa hattın değil VPN ölçülür.",
		homeWifi: []string{
			"Modemin yanına gidip yeniden ölç. Orada iyiyse, oturduğun yerde sinyal zayıf.",
			"5 GHz ağını ya da ağ kablosunu kullan. Tek seferlik bir kablo denemesi suçun Wi-Fi'da olup olmadığını kesin gösterir.",
		},
		homeCable: []string{
			"Başka bir ağ kablosu ve modemde başka bir giriş dene.",
			"Evde çok indiren ya da yükleyen bir cihaz var mı bak, sonra modemi yeniden başlat.",
		},
		texts: map[Blame][]string{
			Fine:     {"Ölçüm sırasında sorun yoktu.", "Yalnızca ara sıra takılıyorsa o sırada yeniden çalıştır: whoselag --seconds 600"},
			Home:     {"Sorun evde, bu bilgisayarla modem arasında. Sağlayıcın yardımcı olamaz."},
			SlowHome: {"Modemin hep yavaş yanıt veriyor. Sorun evde."},
			Line: {"Sorun modeminle sağlayıcın arasında: modem, kablo ya da hat.",
				"Evde yükleme yapan var mı bak. Dolu bir hat da aynı görüntüyü verir.",
				"Yoksa modemi yeniden başlat ve bu sonucu sağlayıcına gönder."},
			SlowLine: {"Modeminle sağlayıcın arası hep yavaş.",
				"Uydu ve mobil internette bu normal. Kablo ya da fiberde bu sonucu sağlayıcına gönder."},
			Beyond: {"Evin ve hattın iyi. Sorun daha uzakta.",
				"Her sitede ve oyunda böyleyse sağlayıcına söyle. Yalnızca bir oyun takılıyorsa sorun o sunucuda."},
			SlowFar: {"Kayıp yok, ama karşı taraf uzakta.", "Sana daha yakın bir sunucu seç."},
			Outside: {"Evin iyi. Sorun modemin ötesinde.",
				"Sağlayıcın ping'e yanıt vermediği için onun payı ile gerisi ayrılamıyor.",
				"Evde yükleme yapan var mı bak. Yoksa bu sonucu sağlayıcına gönder."},
			Unknown: {"Sorun var, ama modemin ping'e yanıt vermiyor.",
				"Bu yüzden ev ile hat ayrılamıyor. Bir kez kabloyla, bir kez Wi-Fi ile ölç: yalnızca Wi-Fi kötüyse sorun evde."},
			NoRouter:  {"Hiçbir şey yanıt vermiyor, modemin bile.", "Wi-Fi'ya ya da kabloya bak. Bazı güvenlik duvarları da bütün ping'leri engeller."},
			NoAnswer:  {"Modemin yanıt veriyor, arkasındaki hiçbir şey vermiyor.", "İnternet kesik ya da bir şey ping'leri engelliyor. Siteler açılıyorsa ikincisi."},
			TooLittle: {"Bir şey söylemek için çok kısa sürdü.", "En az on saniye çalışsın."},
		},
	},
}
