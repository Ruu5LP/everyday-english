package learning

// PresetPhrase is a phrase included in the app's learning catalogue.
type PresetPhrase struct {
	Key      string `json:"key"`
	English  string `json:"english"`
	Meaning  string `json:"meaning"`
	Note     string `json:"note"`
	Category string `json:"category"`
}

type Article struct {
	Title    string `json:"title"`
	Source   string `json:"source"`
	URL      string `json:"url"`
	Category string `json:"category"`
	ImageURL string `json:"image_url"`
}

var PresetPhrases = []PresetPhrase{
	{"bill", "Could I have the bill?", "お会計をお願いします。", "レストランで店員さんに声をかけるときに。", "旅行英語"},
	{"recommend", "What do you recommend?", "おすすめは何ですか？", "お店や旅先でおすすめを聞くときに。", "旅行英語"},
	{"weekend", "How was your weekend?", "週末はどうでしたか？", "会話を始めるときのひと言。", "日常会話"},
	{"mean", "What does that mean?", "それはどういう意味ですか？", "知らない言葉が出てきたときに。", "単語・表現"},
	{"practice", "I'd like to practice speaking.", "話す練習をしたいです。", "学習の目的を伝えるときに。", "勉強法・教材"},
}

var Articles = []Article{
	{"レストランで困らない！旅行前に覚えたいシーン別英会話フレーズ", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/0327-fantaspeak-restaurant-phrase", "旅行英語", "https://image-ej.alc.co.jp/images/g523FWqYYBjnz39nkcULMW.webp"},
	{"ビジネスにも使える英会話のアイスブレイク8選", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/20180727-summer-up2", "日常会話", "https://image-ej.alc.co.jp/images/E7F8UkIKBN70jAIKMo5T.jpeg"},
	{"海外ホテルで使える英会話フレーズ集", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/0418-fantaspeak-restaurant-phrase", "旅行英語", "https://image-ej.alc.co.jp/images/HIoMh0hJZvWAhT5lVLwJ.webp"},
	{"海外旅行で使える英会話フレーズ集｜空港・ホテル・食事・買い物", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/20201029-tabieigo", "旅行英語", "https://image-ej.alc.co.jp/images/CUVlbPdfmw3C72nNR4XsqOz.webp"},
	{"出会ったときのあいさつに使える英会話表現", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/20190125-eikaiwa-10000-01", "日常会話", "https://image-ej.alc.co.jp/images/zm2WACWubVSxfsf1h3.webp"},
	{"会話が弾む！話を展開するときの便利な表現", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/STUDY/20230929-magicphrase-mutoukatsuhiko-04", "単語・表現", "https://image-ej.alc.co.jp/images/8iiy5itfXOYFTk30aTU.webp"},
	{"大人の英語勉強法｜始める順番とおすすめアプリ・本", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/alcbooco/english-otona-20251028", "勉強法・教材", "https://image-ej.alc.co.jp/images/8jOiemyzrRc0xHKyuNd9.webp"},
	{"英会話学習を始める初心者におすすめの学習本", "ENGLISH JOURNAL", "https://ej.alc.co.jp/tag/alcbooco/beginner-eikaiwa-200260310", "勉強法・教材", "https://image-ej.alc.co.jp/images/KO6Gfv6iAvZWPjs7pjvVlMaN.webp"},
	{"マンガ英語多読アプリ「Langaku」教育機関向け導入へ", "ReseEd", "https://reseed.resemom.jp/article/2026/04/16/13045.html", "勉強法・教材", "https://reseed.resemom.jp/imgs/p/dC20Qxpn6hY_91gwvWfrbELUV9k52tvc3d7f/42181.jpg"},
}

func FindPresetPhrase(key string) (PresetPhrase, bool) {
	for _, phrase := range PresetPhrases {
		if phrase.Key == key {
			return phrase, true
		}
	}
	return PresetPhrase{}, false
}
