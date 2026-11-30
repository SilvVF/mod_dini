package main

var GenshinCharacters = CharacterCategory{
	Characters: map[string]CharacterFolder{
		"Mona": {
			Name:    "Mona",
			Sources: map[string]string{"gamebanana": "18959", "local": "Mona"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932fe21c5df.png",
		},
		"Zhongli": {
			Name:    "Zhongli",
			Sources: map[string]string{"gamebanana": "18989", "local": "Zhongli"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699331704ff9b.png",
		},
		"Collei": {
			Name:    "Collei",
			Sources: map[string]string{"gamebanana": "19141", "local": "Collei"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932df3a28a6.png",
		},
		"Venti": {
			Name:    "Venti",
			Sources: map[string]string{"gamebanana": "19340", "local": "Venti"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330d8cecfc.png",
		},
		"Jean": {
			Name:    "Jean",
			Sources: map[string]string{"gamebanana": "19465", "local": "Jean"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f063a44f.png",
		},
		"Noelle": {
			Name:    "Noelle",
			Sources: map[string]string{"gamebanana": "19466", "local": "Noelle"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993303414d99.png",
		},
		"Albedo": {
			Name:    "Albedo",
			Sources: map[string]string{"gamebanana": "19467", "local": "Albedo"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d3bae807.png",
		},
		"Aloy": {
			Name:    "Aloy",
			Sources: map[string]string{"gamebanana": "19469", "local": "Aloy"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d5125cf2.png",
		},
		"Amber": {
			Name:    "Amber",
			Sources: map[string]string{"gamebanana": "19470", "local": "Amber"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d5aa163f.png",
		},
		"AratakiItto": {
			Name:    "Arataki Itto",
			Sources: map[string]string{"gamebanana": "19471", "local": "AratakiItto"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699332ec366c8.png",
		},
		"Barbara": {
			Name:    "Barbara",
			Sources: map[string]string{"gamebanana": "19472", "local": "Barbara"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d7c6f79e.png",
		},
		"Beidou": {
			Name:    "Beidou",
			Sources: map[string]string{"gamebanana": "19473", "local": "Beidou"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d87523d2.png",
		},
		"Bennett": {
			Name:    "Bennett",
			Sources: map[string]string{"gamebanana": "19474", "local": "Bennett"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d9221795.png",
		},
		"Candace": {
			Name:    "Candace",
			Sources: map[string]string{"gamebanana": "19475", "local": "Candace"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d9dba1cf.png",
		},
		"Chongyun": {
			Name:    "Chongyun",
			Sources: map[string]string{"gamebanana": "19476", "local": "Chongyun"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932dd55e406.png",
		},
		"Cyno": {
			Name:    "Cyno",
			Sources: map[string]string{"gamebanana": "19477", "local": "Cyno"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e08a0c67.png",
		},
		"Diluc": {
			Name:    "Diluc",
			Sources: map[string]string{"gamebanana": "19478", "local": "Diluc"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e280d0c8.png",
		},
		"Diona": {
			Name:    "Diona",
			Sources: map[string]string{"gamebanana": "19479", "local": "Diona"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e3287a41.png",
		},
		"Dori": {
			Name:    "Dori",
			Sources: map[string]string{"gamebanana": "19480", "local": "Dori"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e3c01b1c.png",
		},
		"Eula": {
			Name:    "Eula",
			Sources: map[string]string{"gamebanana": "19481", "local": "Eula"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e652c5b5.png",
		},
		"Fischl": {
			Name:    "Fischl",
			Sources: map[string]string{"gamebanana": "19482", "local": "Fischl"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e7a2b8a9.png",
		},
		"Ganyu": {
			Name:    "Ganyu",
			Sources: map[string]string{"gamebanana": "19483", "local": "Ganyu"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932eae9695e.png",
		},
		"Gorou": {
			Name:    "Gorou",
			Sources: map[string]string{"gamebanana": "19484", "local": "Gorou"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932eb9492b7.png",
		},
		"HuTao": {
			Name:    "Hu Tao",
			Sources: map[string]string{"gamebanana": "19485", "local": "HuTao"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ec3bbbdc.png",
		},
		"KaedeharaKazuha": {
			Name:    "Kaedehara Kazuha",
			Sources: map[string]string{"gamebanana": "19486", "local": "KaedeharaKazuha"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699332f650bbf.png",
		},
		"Kaeya": {
			Name:    "Kaeya",
			Sources: map[string]string{"gamebanana": "19487", "local": "Kaeya"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f1e68869.png",
		},
		"KamisatoAyaka": {
			Name:    "Kamisato Ayaka",
			Sources: map[string]string{"gamebanana": "19488", "local": "KamisatoAyaka"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993330145d9c.png",
		},
		"KamisatoAyato": {
			Name:    "Kamisato Ayato",
			Sources: map[string]string{"gamebanana": "19489", "local": "KamisatoAyato"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933310565c1.png",
		},
		"Keqing": {
			Name:    "Keqing",
			Sources: map[string]string{"gamebanana": "19490", "local": "Keqing"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f38b093a.png",
		},
		"Klee": {
			Name:    "Klee",
			Sources: map[string]string{"gamebanana": "19491", "local": "Klee"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f5fd73b2.png",
		},
		"KujouSara": {
			Name:    "Kujou Sara",
			Sources: map[string]string{"gamebanana": "19492", "local": "KujouSara"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993331b0c362.png",
		},
		"KukiShinobu": {
			Name:    "Kuki Shinobu",
			Sources: map[string]string{"gamebanana": "19493", "local": "KukiShinobu"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933326a6142.png",
		},
		"Lisa": {
			Name:    "Lisa",
			Sources: map[string]string{"gamebanana": "19494", "local": "Lisa"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f8ed388c.png",
		},
		"Nilou": {
			Name:    "Nilou",
			Sources: map[string]string{"gamebanana": "19495", "local": "Nilou"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993302093723.png",
		},
		"Ningguang": {
			Name:    "Ningguang",
			Sources: map[string]string{"gamebanana": "19496", "local": "Ningguang"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993302a0b91b.png",
		},
		"Qiqi": {
			Name:    "Qiqi",
			Sources: map[string]string{"gamebanana": "19497", "local": "Qiqi"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993304b1bb52.png",
		},
		"RaidenShogun": {
			Name:    "Raiden Shogun",
			Sources: map[string]string{"gamebanana": "19498", "local": "RaidenShogun"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699333314a08a.png",
		},
		"Razor": {
			Name:    "Razor",
			Sources: map[string]string{"gamebanana": "19499", "local": "Razor"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993305860663.png",
		},
		"Rosaria": {
			Name:    "Rosaria",
			Sources: map[string]string{"gamebanana": "19500", "local": "Rosaria"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933061bb351.png",
		},
		"SangonomiyaKokomi": {
			Name:    "Sangonomiya Kokomi",
			Sources: map[string]string{"gamebanana": "19501", "local": "SangonomiyaKokomi"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993333c1c211.png",
		},
		"Sayu": {
			Name:    "Sayu",
			Sources: map[string]string{"gamebanana": "19502", "local": "Sayu"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993306ea0139.png",
		},
		"Shenhe": {
			Name:    "Shenhe",
			Sources: map[string]string{"gamebanana": "19503", "local": "Shenhe"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330838b99c.png",
		},
		"Heizou": {
			Name:    "Shikanoin Heizou",
			Sources: map[string]string{"gamebanana": "19504", "local": "Heizou"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699333be40587.png",
		},
		"Sucrose": {
			Name:    "Sucrose",
			Sources: map[string]string{"gamebanana": "19506", "local": "Sucrose"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330a55dfd5.png",
		},
		"Tartaglia": {
			Name:    "Tartaglia",
			Sources: map[string]string{"gamebanana": "19507", "local": "Tartaglia"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330b013dcc.png",
		},
		"Thoma": {
			Name:    "Thoma",
			Sources: map[string]string{"gamebanana": "19508", "local": "Thoma"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330baadb44.png",
		},
		"Tighnari": {
			Name:    "Tighnari",
			Sources: map[string]string{"gamebanana": "19509", "local": "Tighnari"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330c498088.png",
		},
		"TravelerBoy": {
			Name:    "Aether",
			Sources: map[string]string{"gamebanana": "19510", "local": "TravelerBoy"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699334094eb4e.png",
		},
		"Xiangling": {
			Name:    "Xiangling",
			Sources: map[string]string{"gamebanana": "19511", "local": "Xiangling"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330f7b4719.png",
		},
		"Xiao": {
			Name:    "Xiao",
			Sources: map[string]string{"gamebanana": "19512", "local": "Xiao"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993310d13de9.png",
		},
		"Xingqiu": {
			Name:    "Xingqiu",
			Sources: map[string]string{"gamebanana": "19513", "local": "Xingqiu"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699331222237d.png",
		},
		"Xinyan": {
			Name:    "Xinyan",
			Sources: map[string]string{"gamebanana": "19514", "local": "Xinyan"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993312caf45e.png",
		},
		"YaeMiko": {
			Name:    "Yae Miko",
			Sources: map[string]string{"gamebanana": "19515", "local": "YaeMiko"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993334985ffb.png",
		},
		"Yanfei": {
			Name:    "Yanfei",
			Sources: map[string]string{"gamebanana": "19516", "local": "Yanfei"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993313a4a57a.png",
		},
		"Yelan": {
			Name:    "Yelan",
			Sources: map[string]string{"gamebanana": "19517", "local": "Yelan"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993314e83bf5.png",
		},
		"Yoimiya": {
			Name:    "Yoimiya",
			Sources: map[string]string{"gamebanana": "19518", "local": "Yoimiya"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933158b4c66.png",
		},
		"YunJin": {
			Name:    "Yun Jin",
			Sources: map[string]string{"gamebanana": "19519", "local": "YunJin"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933165a17e5.png",
		},
		"TravelerGirl": {
			Name:    "Lumine",
			Sources: map[string]string{"gamebanana": "19763", "local": "TravelerGirl"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933429707b7.png",
		},
		"Layla": {
			Name:    "Layla",
			Sources: map[string]string{"gamebanana": "20057", "local": "Layla"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f843faf0.png",
		},
		"Nahida": {
			Name:    "Nahida",
			Sources: map[string]string{"gamebanana": "20058", "local": "Nahida"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ff7540e5.png",
		},
		"Faruzan": {
			Name:    "Faruzan",
			Sources: map[string]string{"gamebanana": "20310", "local": "Faruzan"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e6f74356.png",
		},
		"Wanderer": {
			Name:    "Wanderer",
			Sources: map[string]string{"gamebanana": "20311", "local": "Wanderer"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330e31bdb0.png",
		},
		"Paimon": {
			Name:    "Paimon",
			Sources: map[string]string{"gamebanana": "20975", "local": "Paimon"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69935c6dea10e.png",
		},
		"YaoYao": {
			Name:    "Yaoyao",
			Sources: map[string]string{"gamebanana": "21034", "local": "YaoYao"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699331446cfd1.png",
		},
		"Dehya": {
			Name:    "Dehya",
			Sources: map[string]string{"gamebanana": "21555", "local": "Dehya"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e1dcc970.png",
		},
		"Alhaitham": {
			Name:    "Alhaitham",
			Sources: map[string]string{"gamebanana": "21708", "local": "Alhaitham"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d4662c4f.png",
		},
		"Kaveh": {
			Name:    "Kaveh",
			Sources: map[string]string{"gamebanana": "22586", "local": "Kaveh"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f2e335b8.png",
		},
		"Baizhu": {
			Name:    "Baizhu",
			Sources: map[string]string{"gamebanana": "22790", "local": "Baizhu"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d7215f94.png",
		},
		"Kirara": {
			Name:    "Kirara",
			Sources: map[string]string{"gamebanana": "22960", "local": "Kirara"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f4d9533a.png",
		},
		"Mika": {
			Name:    "Mika",
			Sources: map[string]string{"gamebanana": "23151", "local": "Mika"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932fd7f32b1.png",
		},
		"Charlotte": {
			Name:    "Charlotte",
			Sources: map[string]string{"gamebanana": "23440", "local": "Charlotte"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932da73b40f.png",
		},
		"Lyney": {
			Name:    "Lyney",
			Sources: map[string]string{"gamebanana": "24623", "local": "Lyney"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993328ea3356.png",
		},
		"Lynette": {
			Name:    "Lynette",
			Sources: map[string]string{"gamebanana": "24624", "local": "Lynette"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f9b86b11.png",
		},
		"Freminet": {
			Name:    "Freminet",
			Sources: map[string]string{"gamebanana": "24625", "local": "Freminet"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e8ec7bb6.png",
		},
		"Neuvillette": {
			Name:    "Neuvillette",
			Sources: map[string]string{"gamebanana": "25403", "local": "Neuvillette"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330164c084.png",
		},
		"Furina": {
			Name:    "Furina",
			Sources: map[string]string{"gamebanana": "25471", "local": "Furina"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e994a69a.png",
		},
		"Wriothesley": {
			Name:    "Wriothesley",
			Sources: map[string]string{"gamebanana": "25512", "local": "Wriothesley"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330ed39887.png",
		},
		"Navia": {
			Name:    "Navia",
			Sources: map[string]string{"gamebanana": "26790", "local": "Navia"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933001a1776.png",
		},
		"Chevreuse": {
			Name:    "Chevreuse",
			Sources: map[string]string{"gamebanana": "27117", "local": "Chevreuse"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932dbca5b06.png",
		},
		"Xianyun": {
			Name:    "Xianyun",
			Sources: map[string]string{"gamebanana": "27548", "local": "Xianyun"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933102893b8.png",
		},
		"GaMing": {
			Name:    "Gaming",
			Sources: map[string]string{"gamebanana": "27550", "local": "GaMing"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ea3caddc.png",
		},
		"Chiori": {
			Name:    "Chiori",
			Sources: map[string]string{"gamebanana": "28268", "local": "Chiori"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932dc6f3ace.png",
		},
		"Arlecchino": {
			Name:    "Arlecchino",
			Sources: map[string]string{"gamebanana": "28961", "local": "Arlecchino"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d67618a3.png",
		},
		"Clorinde": {
			Name:    "Clorinde",
			Sources: map[string]string{"gamebanana": "29719", "local": "Clorinde"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932de9f269c.png",
		},
		"Sethos": {
			Name:    "Sethos",
			Sources: map[string]string{"gamebanana": "29730", "local": "Sethos"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933079266b4.png",
		},
		"Sigewinne": {
			Name:    "Sigewinne",
			Sources: map[string]string{"gamebanana": "30166", "local": "Sigewinne"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69933090c9df2.png",
		},
		"Emilie": {
			Name:    "Emilie",
			Sources: map[string]string{"gamebanana": "31115", "local": "Emilie"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e50a054a.png",
		},
		"Kachina": {
			Name:    "Kachina",
			Sources: map[string]string{"gamebanana": "31499", "local": "Kachina"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f10e91a7.png",
		},
		"Mualani": {
			Name:    "Mualani",
			Sources: map[string]string{"gamebanana": "31500", "local": "Mualani"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932fecbaa21.png",
		},
		"Mavuika": {
			Name:    "Mavuika",
			Sources: map[string]string{"gamebanana": "31621", "local": "Mavuika"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932fcd359d0.png",
		},
		"Kinich": {
			Name:    "Kinich",
			Sources: map[string]string{"gamebanana": "32109", "local": "Kinich"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f43376b0.png",
		},
		"Xilonen": {
			Name:    "Xilonen",
			Sources: map[string]string{"gamebanana": "32435", "local": "Xilonen"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993311761608.png",
		},
		"Citlali": {
			Name:    "Citlali",
			Sources: map[string]string{"gamebanana": "32438", "local": "Citlali"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ddfa4c9f.png",
		},
		"Ororon": {
			Name:    "Ororon",
			Sources: map[string]string{"gamebanana": "33339", "local": "Ororon"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993303ed8608.png",
		},
		"Chasca": {
			Name:    "Chasca",
			Sources: map[string]string{"gamebanana": "33346", "local": "Chasca"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932db235576.png",
		},
		"LanYan": {
			Name:    "Lan Yan",
			Sources: map[string]string{"gamebanana": "34699", "local": "LanYan"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f6fb0dee.png",
		},
		"Mizuki": {
			Name:    "Yumemizuki Mizuki",
			Sources: map[string]string{"gamebanana": "35144", "local": "Mizuki"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993335513480.png",
		},
		"Varesa": {
			Name:    "Varesa",
			Sources: map[string]string{"gamebanana": "35962", "local": "Varesa"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/699330ced3655.png",
		},
		"Iansan": {
			Name:    "Iansan",
			Sources: map[string]string{"gamebanana": "35985", "local": "Iansan"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ed04c33c.png",
		},
		"Escoffier": {
			Name:    "Escoffier",
			Sources: map[string]string{"gamebanana": "36767", "local": "Escoffier"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e5ac3add.png",
		},
		"Ifa": {
			Name:    "Ifa",
			Sources: map[string]string{"gamebanana": "37119", "local": "Ifa"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932edb641b6.png",
		},
		"Skirk": {
			Name:    "Skirk",
			Sources: map[string]string{"gamebanana": "37532", "local": "Skirk"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993309b02d21.png",
		},
		"Dahlia": {
			Name:    "Dahlia",
			Sources: map[string]string{"gamebanana": "37552", "local": "Dahlia"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e1316bc7.png",
		},
		"Ineffa": {
			Name:    "Ineffa",
			Sources: map[string]string{"gamebanana": "38532", "local": "Ineffa"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ef0a8418.png",
		},
		"Lauma": {
			Name:    "Lauma",
			Sources: map[string]string{"gamebanana": "39453", "local": "Lauma"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932f7a53f34.png",
		},
		"Aino": {
			Name:    "Aino",
			Sources: map[string]string{"gamebanana": "39454", "local": "Aino"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932d301ab99.png",
		},
		"Flins": {
			Name:    "Flins",
			Sources: map[string]string{"gamebanana": "39455", "local": "Flins"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e846579b.png",
		},
		"Nefer": {
			Name:    "Nefer",
			Sources: map[string]string{"gamebanana": "40519", "local": "Nefer"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993300c3dc33.png",
		},
		"Manekin": {
			Name:    "Manekin",
			Sources: map[string]string{"gamebanana": "40553", "local": "Manekin"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69935c78c255a.png",
		},
		"Manekina": {
			Name:    "Manekina",
			Sources: map[string]string{"gamebanana": "40554", "local": "Manekina"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69935c83af320.png",
		},
		"Jahoda": {
			Name:    "Jahoda",
			Sources: map[string]string{"gamebanana": "41469", "local": "Jahoda"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932efb93d24.png",
		},
		"Durin": {
			Name:    "Durin",
			Sources: map[string]string{"gamebanana": "41470", "local": "Durin"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932e4680076.png",
		},
		"Columbina": {
			Name:    "Columbina",
			Sources: map[string]string{"gamebanana": "42455", "local": "Columbina"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932dfea0fac.png",
		},
		"Zibai": {
			Name:    "Zibai",
			Sources: map[string]string{"gamebanana": "42456", "local": "Zibai"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6993317a6a00a.png",
		},
		"Illuga": {
			Name:    "Illuga",
			Sources: map[string]string{"gamebanana": "42457", "local": "Illuga"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69932ee615aa4.png",
		},
		"Varka": {
			Name:    "Varka",
			Sources: map[string]string{"gamebanana": "43740", "local": "Varka"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69a19de2a4b79.png",
		},
		"Linnea": {
			Name:    "Linnea",
			Sources: map[string]string{"gamebanana": "44803", "local": "Linnea"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69d8667c3a3f8.png",
		},
		"Prune": {
			Name:    "Prune",
			Sources: map[string]string{"gamebanana": "45457", "local": "Prune"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69fb64d83b862.png",
		},
		"Lohen": {
			Name:    "Lohen",
			Sources: map[string]string{"gamebanana": "45458", "local": "Lohen"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69fb64e175f12.png",
		},
		"Nicole": {
			Name:    "Nicole",
			Sources: map[string]string{"gamebanana": "45459", "local": "Nicole"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/69fb64e8a7365.png",
		},
		"Sandrone": {
			Name:    "Sandrone",
			Sources: map[string]string{"gamebanana": "47014", "local": "Sandrone"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6a45352916e51.png",
		},
		"Alyosha": {
			Name:    "Alyosha",
			Sources: map[string]string{"gamebanana": "48152", "local": "Alyosha"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6a7c52c17d45c.png",
		},
		"Odette": {
			Name:    "Odette",
			Sources: map[string]string{"gamebanana": "48177", "local": "Odette"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6a7d1517722fb.png",
		},
		"Vodyanitsa": {
			Name:    "Vodyanitsa",
			Sources: map[string]string{"gamebanana": "49490", "local": "Vodyanitsa"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6ab6236bd1d35.png",
		},
		"Vesna": {
			Name:    "Vesna",
			Sources: map[string]string{"gamebanana": "49500", "local": "Vesna"},
			Icon:    "https://images.gamebanana.com/img/ico/ModCategory/6ab6a50b0613e.png",
		},
	},
}
