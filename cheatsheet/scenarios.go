package main

// Scenario is a slide of the landing page carousel.
type Scenario struct {
	Name, Description string
	TIK               string
	Args              []string
	Translations      []Translation
}

// Translation is the text a reader sees in the given locale.
type Translation struct {
	Locale string
	Text   string
	Forms  []Form // Instead of Text, to show how the arguments change the sentence.
}

// Form is the text for one of the cases a translated ICU message distinguishes.
type Form struct {
	Case string // Plural category or gender, as in the ICU message.
	Text string
}

// languageNames maps the locales of the translations to their English names.
var languageNames = map[string]string{
	"ar":      "Arabic",
	"bn":      "Bengali",
	"de":      "German",
	"en":      "English",
	"es":      "Spanish",
	"fa":      "Persian",
	"fr":      "French",
	"he":      "Hebrew",
	"hi":      "Hindi",
	"id":      "Indonesian",
	"it":      "Italian",
	"ja":      "Japanese",
	"ko":      "Korean",
	"nl":      "Dutch",
	"pl":      "Polish",
	"pt":      "Portuguese",
	"ru":      "Russian",
	"sv":      "Swedish",
	"th":      "Thai",
	"tr":      "Turkish",
	"uk":      "Ukrainian",
	"vi":      "Vietnamese",
	"zh":      "Chinese",
	"zh-Hant": "Traditional Chinese",
}

// rtlLocales are the locales written from right to left.
var rtlLocales = map[string]bool{"ar": true, "fa": true, "he": true}

// callEnd returns the part of the example call that follows the TIK,
// with every argument on its own line. It's a Go string because templ
// collapses whitespace in text, even inside <pre>.
func (s Scenario) callEnd() string {
	end := "`,"
	for _, arg := range s.Args {
		end += "\n" + arg + ","
	}
	return end
}

// scenarios are the slides in the order they're shown.
// Dates, times and prices in the translations are formatted as defined by CLDR,
// including its no-break spaces (\u00a0 and \u202f) and direction marks (\u200e
// and \u200f). Persian spelling needs zero-width non-joiners (\u200c).
var scenarios = []Scenario{
	{
		Name:        "Plurals",
		Description: "Write one plural form. Translations add the forms their language needs.",
		TIK:         "You have {# unread messages}.",
		Args:        []string{"unreadCount"},
		Translations: []Translation{
			{Locale: "en", Text: "You have 3 unread messages."},
			{Locale: "de", Text: "Sie haben 3 ungelesene Nachrichten."},
			{Locale: "uk", Forms: []Form{
				{"few", "У вас 3 непрочитані повідомлення."},
				{"many", "У вас 5 непрочитаних повідомлень."},
			}},
			{Locale: "ja", Text: "未読メッセージが3件あります。"},
			{Locale: "fr", Text: "Vous avez 3 messages non lus."},
			{Locale: "es", Text: "Tienes 3 mensajes sin leer."},
			{Locale: "it", Text: "Hai 3 messaggi non letti."},
			{Locale: "pt", Text: "Você tem 3 mensagens não lidas."},
			{Locale: "nl", Text: "Je hebt 3 ongelezen berichten."},
			{Locale: "sv", Text: "Du har 3 olästa meddelanden."},
			{Locale: "pl", Forms: []Form{
				{"few", "Masz 3 nieprzeczytane wiadomości."},
				{"many", "Masz 5 nieprzeczytanych wiadomości."},
			}},
			{Locale: "ru", Forms: []Form{
				{"few", "У вас 3 непрочитанных сообщения."},
				{"many", "У вас 5 непрочитанных сообщений."},
			}},
			{Locale: "tr", Text: "3 okunmamış mesajınız var."},
			{Locale: "ar", Forms: []Form{
				{"two", "لديك رسالتان غير مقروءتين."},
				{"few", "لديك 3 رسائل غير مقروءة."},
				{"many", "لديك 11 رسالة غير مقروءة."},
			}},
			{Locale: "he", Text: "יש לך 3 הודעות שלא נקראו."},
			{Locale: "fa", Text: "شما ۳ پیام خوانده\u200cنشده دارید."},
			{Locale: "hi", Text: "आपके पास 3 अपठित संदेश हैं।"},
			{Locale: "bn", Text: "আপনার ৩টি অপঠিত বার্তা আছে।"},
			{Locale: "th", Text: "คุณมีข้อความที่ยังไม่ได้อ่าน 3 ข้อความ"},
			{Locale: "vi", Text: "Bạn có 3 tin nhắn chưa đọc."},
			{Locale: "id", Text: "Anda memiliki 3 pesan yang belum dibaca."},
			{Locale: "zh", Text: "您有 3 条未读消息。"},
			{Locale: "zh-Hant", Text: "您有 3 則未讀訊息。"},
			{Locale: "ko", Text: "읽지 않은 메시지가 3개 있습니다."},
		},
	},
	{
		Name:        "Names and gender",
		Description: "A name carries its gender, for languages where it changes the sentence.",
		TIK:         "{name} shared a photo.",
		Args:        []string{"author"},
		Translations: []Translation{
			{Locale: "en", Text: "Martha shared a photo."},
			{Locale: "de", Text: "Martha hat ein Foto geteilt."},
			{Locale: "uk", Forms: []Form{
				{"female", "Martha поділилася фотографією."},
				{"male", "John поділився фотографією."},
			}},
			{Locale: "ja", Text: "Marthaさんが写真を共有しました。"},
			{Locale: "fr", Text: "Martha a partagé une photo."},
			{Locale: "es", Text: "Martha compartió una foto."},
			{Locale: "it", Text: "Martha ha condiviso una foto."},
			{Locale: "pt", Text: "Martha compartilhou uma foto."},
			{Locale: "nl", Text: "Martha heeft een foto gedeeld."},
			{Locale: "sv", Text: "Martha delade ett foto."},
			{Locale: "pl", Forms: []Form{
				{"female", "Martha udostępniła zdjęcie."},
				{"male", "John udostępnił zdjęcie."},
			}},
			{Locale: "ru", Forms: []Form{
				{"female", "Martha поделилась фотографией."},
				{"male", "John поделился фотографией."},
			}},
			{Locale: "tr", Text: "Martha bir fotoğraf paylaştı."},
			{Locale: "ar", Forms: []Form{
				{"female", "شاركت Martha صورة."},
				{"male", "شارك John صورة."},
			}},
			{Locale: "he", Forms: []Form{
				{"female", "Martha שיתפה תמונה."},
				{"male", "John שיתף תמונה."},
			}},
			{Locale: "fa", Text: "Martha یک عکس به اشتراک گذاشت."},
			{Locale: "hi", Text: "Martha ने एक फ़ोटो साझा की।"},
			{Locale: "bn", Text: "Martha একটি ছবি শেয়ার করেছেন।"},
			{Locale: "th", Text: "Martha แชร์รูปภาพ"},
			{Locale: "vi", Text: "Martha đã chia sẻ một bức ảnh."},
			{Locale: "id", Text: "Martha membagikan foto."},
			{Locale: "zh", Text: "Martha 分享了一张照片。"},
			{Locale: "zh-Hant", Text: "Martha 分享了一張照片。"},
			{Locale: "ko", Text: "Martha님이 사진을 공유했습니다."},
		},
	},
	{
		Name:        "Dates and times",
		Description: "Choose how much detail to show. Each language brings its own format.",
		TIK:         "The event starts on {date-long} at {time-short}.",
		Args:        []string{"startTime", "startTime"},
		Translations: []Translation{
			{Locale: "en", Text: "The event starts on March 14, 2026 at 6:30\u202fPM."},
			{Locale: "de", Text: "Die Veranstaltung beginnt am 14. März 2026 um 18:30 Uhr."},
			{Locale: "uk", Text: "Подія розпочнеться 14 березня 2026\u202fр. о 18:30."},
			{Locale: "ja", Text: "イベントは2026年3月14日18:30に始まります。"},
			{Locale: "fr", Text: "L’événement commence le 14 mars 2026 à 18:30."},
			{Locale: "es", Text: "El evento empieza el 14 de marzo de 2026 a las 18:30."},
			{Locale: "it", Text: "L’evento inizia il 14 marzo 2026 alle 18:30."},
			{Locale: "pt", Text: "O evento começa em 14 de março de 2026 às 18:30."},
			{Locale: "nl", Text: "Het evenement begint op 14 maart 2026 om 18:30."},
			{Locale: "sv", Text: "Evenemanget börjar den 14 mars 2026 kl. 18:30."},
			{Locale: "pl", Text: "Wydarzenie rozpocznie się 14 marca 2026 o 18:30."},
			{Locale: "ru", Text: "Мероприятие начнётся 14 марта 2026\u202fг. в 18:30."},
			{Locale: "tr", Text: "Etkinlik başlangıcı: 14 Mart 2026 18:30."},
			{Locale: "ar", Text: "تبدأ الفعالية في 14 مارس 2026 الساعة 6:30\u00a0م."},
			{Locale: "he", Text: "האירוע מתחיל ב-14 במרץ 2026 בשעה 18:30."},
			{Locale: "fa", Text: "رویداد در ۲۳ اسفند ۱۴۰۴ ساعت ۱۸:۳۰ آغاز می\u200cشود."},
			{Locale: "hi", Text: "कार्यक्रम 14 मार्च 2026 को 6:30 pm पर शुरू होगा।"},
			{Locale: "bn", Text: "অনুষ্ঠানটি ১৪ মার্চ, ২০২৬ তারিখে ৬:৩০ PM-এ শুরু হবে।"},
			{Locale: "th", Text: "กิจกรรมเริ่มวันที่ 14 มีนาคม 2569 เวลา 18:30 น."},
			{Locale: "vi", Text: "Sự kiện bắt đầu vào 14 tháng 3, 2026 lúc 18:30."},
			{Locale: "id", Text: "Acara dimulai pada 14 Maret 2026 pukul 18.30."},
			{Locale: "zh", Text: "活动将于2026年3月14日18:30开始。"},
			{Locale: "zh-Hant", Text: "活動將於2026年3月14日下午6:30開始。"},
			{Locale: "ko", Text: "이벤트는 2026년 3월 14일 오후 6:30에 시작됩니다."},
		},
	},
	{
		Name:        "Prices",
		Description: "Pass an amount with its currency. Each language formats it its own way.",
		TIK:         "Your total is {currency}.",
		Args:        []string{"total"},
		Translations: []Translation{
			{Locale: "en", Text: "Your total is €1,299.00."},
			{Locale: "de", Text: "Ihre Gesamtsumme beträgt 1.299,00\u00a0€."},
			{Locale: "uk", Text: "Загальна сума: 1\u00a0299,00\u00a0EUR."},
			{Locale: "ja", Text: "合計は€1,299.00です。"},
			{Locale: "fr", Text: "Votre total est de 1\u202f299,00\u00a0€."},
			{Locale: "es", Text: "Tu total es de 1299,00\u00a0€."},
			{Locale: "it", Text: "Il totale è 1299,00\u00a0€."},
			{Locale: "pt", Text: "Seu total é €\u00a01.299,00."},
			{Locale: "nl", Text: "Je totaal is €\u00a01.299,00."},
			{Locale: "sv", Text: "Din totalsumma är 1\u00a0299,00\u00a0€."},
			{Locale: "pl", Text: "Łączna kwota: 1299,00\u00a0€."},
			{Locale: "ru", Text: "Общая сумма: 1\u00a0299,00\u00a0€."},
			{Locale: "tr", Text: "Toplam tutar: €1.299,00."},
			{Locale: "ar", Text: "المجموع: \u200f1,299.00\u00a0€."},
			{Locale: "he", Text: "הסכום הכולל: \u200f1,299.00\u00a0\u200f€."},
			{Locale: "fa", Text: "مجموع شما \u200e€۱٬۲۹۹٫۰۰ است."},
			{Locale: "hi", Text: "आपका कुल योग €1,299.00 है।"},
			{Locale: "bn", Text: "আপনার মোট মূল্য ১,২৯৯.০০€।"},
			{Locale: "th", Text: "ยอดรวมของคุณคือ €1,299.00"},
			{Locale: "vi", Text: "Tổng cộng của bạn là 1.299,00\u00a0€."},
			{Locale: "id", Text: "Total Anda €1.299,00."},
			{Locale: "zh", Text: "您的总金额为€1,299.00。"},
			{Locale: "zh-Hant", Text: "您的總金額為€1,299.00。"},
			{Locale: "ko", Text: "총액은 €1,299.00입니다."},
		},
	},
	{
		Name:        "Ambiguous words",
		Description: "Is “Order” a sort order or a purchase? A context in brackets settles it.",
		TIK:         "[order submission] Order",
		Translations: []Translation{
			{Locale: "en", Text: "Order"},
			{Locale: "de", Text: "Bestellen"},
			{Locale: "uk", Text: "Замовити"},
			{Locale: "ja", Text: "注文する"},
			{Locale: "fr", Text: "Commander"},
			{Locale: "es", Text: "Realizar pedido"},
			{Locale: "it", Text: "Ordina"},
			{Locale: "pt", Text: "Fazer pedido"},
			{Locale: "nl", Text: "Bestellen"},
			{Locale: "sv", Text: "Beställ"},
			{Locale: "pl", Text: "Zamów"},
			{Locale: "ru", Text: "Заказать"},
			{Locale: "tr", Text: "Sipariş ver"},
			{Locale: "ar", Text: "اطلب"},
			{Locale: "he", Text: "ביצוע הזמנה"},
			{Locale: "fa", Text: "ثبت سفارش"},
			{Locale: "hi", Text: "ऑर्डर करें"},
			{Locale: "bn", Text: "অর্ডার করুন"},
			{Locale: "th", Text: "สั่งซื้อ"},
			{Locale: "vi", Text: "Đặt hàng"},
			{Locale: "id", Text: "Buat pesanan"},
			{Locale: "zh", Text: "下单"},
			{Locale: "zh-Hant", Text: "送出訂單"},
			{Locale: "ko", Text: "주문하기"},
		},
	},
	{
		Name:        "Any source language",
		Description: "Your source text can be Japanese, which needs no plural forms.",
		TIK:         "あなたには{#}件のメッセージがあります。",
		Args:        []string{"messageCount"},
		Translations: []Translation{
			{Locale: "ja", Text: "あなたには3件のメッセージがあります。"},
			{Locale: "en", Text: "You have 3 messages."},
			{Locale: "de", Text: "Sie haben 3 Nachrichten."},
			{Locale: "uk", Text: "У вас 3 повідомлення."},
			{Locale: "fr", Text: "Vous avez 3 messages."},
			{Locale: "es", Text: "Tienes 3 mensajes."},
			{Locale: "it", Text: "Hai 3 messaggi."},
			{Locale: "pt", Text: "Você tem 3 mensagens."},
			{Locale: "nl", Text: "Je hebt 3 berichten."},
			{Locale: "sv", Text: "Du har 3 meddelanden."},
			{Locale: "pl", Text: "Masz 3 wiadomości."},
			{Locale: "ru", Text: "У вас 3 сообщения."},
			{Locale: "tr", Text: "3 mesajınız var."},
			{Locale: "ar", Text: "لديك 3 رسائل."},
			{Locale: "he", Text: "יש לך 3 הודעות."},
			{Locale: "fa", Text: "شما ۳ پیام دارید."},
			{Locale: "hi", Text: "आपके पास 3 संदेश हैं।"},
			{Locale: "bn", Text: "আপনার ৩টি বার্তা আছে।"},
			{Locale: "th", Text: "คุณมี 3 ข้อความ"},
			{Locale: "vi", Text: "Bạn có 3 tin nhắn."},
			{Locale: "id", Text: "Anda memiliki 3 pesan."},
			{Locale: "zh", Text: "您有 3 条消息。"},
			{Locale: "zh-Hant", Text: "您有 3 則訊息。"},
			{Locale: "ko", Text: "메시지가 3개 있습니다."},
		},
	},
	{
		Name:        "All together",
		Description: "Combine placeholders. The arguments follow in the same order.",
		TIK:         "{name} sent you {# files} at {time-short}.",
		Args:        []string{"sender", "fileCount", "sentTime"},
		Translations: []Translation{
			{Locale: "en", Text: "Martha sent you 3 files at 6:30\u202fPM."},
			{Locale: "de", Text: "Martha hat Ihnen um 18:30 Uhr 3 Dateien gesendet."},
			{Locale: "uk", Text: "Martha надіслала вам 3 файли о 18:30."},
			{Locale: "ja", Text: "18:30にMarthaさんから3件のファイルが届きました。"},
			{Locale: "fr", Text: "Martha vous a envoyé 3 fichiers à 18:30."},
			{Locale: "es", Text: "Martha te envió 3 archivos a las 18:30."},
			{Locale: "it", Text: "Martha ti ha inviato 3 file alle 18:30."},
			{Locale: "pt", Text: "Martha enviou 3 arquivos para você às 18:30."},
			{Locale: "nl", Text: "Martha heeft je 3 bestanden gestuurd om 18:30."},
			{Locale: "sv", Text: "Martha skickade 3 filer till dig kl. 18:30."},
			{Locale: "pl", Text: "Martha wysłała Ci 3 pliki o 18:30."},
			{Locale: "ru", Text: "Martha отправила вам 3 файла в 18:30."},
			{Locale: "tr", Text: "Martha size 3 dosya gönderdi (18:30)."},
			{Locale: "ar", Text: "أرسلت Martha إليك 3 ملفات الساعة 6:30\u00a0م."},
			{Locale: "he", Text: "Martha שלחה לך 3 קבצים בשעה 18:30."},
			{Locale: "fa", Text: "Martha ساعت ۱۸:۳۰ برای شما ۳ فایل فرستاد."},
			{Locale: "hi", Text: "Martha ने आपको 6:30 pm पर 3 फ़ाइलें भेजीं।"},
			{Locale: "bn", Text: "Martha আপনাকে ৬:৩০ PM-এ ৩টি ফাইল পাঠিয়েছেন।"},
			{Locale: "th", Text: "Martha ส่งไฟล์ 3 ไฟล์ให้คุณเมื่อเวลา 18:30 น."},
			{Locale: "vi", Text: "Martha đã gửi cho bạn 3 tệp lúc 18:30."},
			{Locale: "id", Text: "Martha mengirimi Anda 3 file pada pukul 18.30."},
			{Locale: "zh", Text: "Martha 在 18:30 给您发送了 3 个文件。"},
			{Locale: "zh-Hant", Text: "Martha 在下午6:30傳送了 3 個檔案給您。"},
			{Locale: "ko", Text: "Martha님이 오후 6:30에 파일 3개를 보냈습니다."},
		},
	},
}
