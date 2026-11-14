package telegram

import "github.com/KostyaTarasov/shavometrbot/internal/domain"

const (
	statsForbiddenText = "Статистика доступна только администраторам."
	statsRatioZeroFmt  = "%d/%d"
	statsRatioPctFmt   = "%d/%d (%d%%)"
	statsText          = "📊 <b>Шавометр в цифрах</b>\n\n" +
		"Всего пользователей: <b>%d</b>\n" +
		"Новые за 7 дней: <b>%d</b> (до этого: %d)\n" +
		"Активные сегодня: <b>%d</b>\n" +
		"Активные за 7 дней: <b>%d</b> (до этого: %d)\n" +
		"Удержание (из новых 8–14 дн.): <b>%s</b>\n\n" +
		"<b>Вовлечённость и качество</b>\n" +
		"С хотя бы 1 оценкой: <b>%s</b>\n" +
		"Мест с 3+ оценками: <b>%d</b>\n" +
		"Открыли карточку и оценили (7 дн.): <b>%s</b>\n" +
		"Пустые поиски (7 дн.): <b>%s</b>\n\n" +
		"<b>За 7 дней</b>\n" +
		"Добавлено: заведения %d · блюда %d · оценки %d\n" +
		"Оценки: виджет %d · кнопки %d · текст %d\n" +
		"Виджеты: отпр. %d · seen %d · текст %d\n" +
		"Ссылки: %d (новых: %d) · инлайн: %d"
	statsSourcesText = "\n\n<b>Топ источников новых пользователей за 7 дней</b>"
	statsSourceLine  = "\n%s: %d"
	statsUntagged    = "Без метки"

	btnLangRU = "🇷🇺 Русский"
	btnLangEN = "🇬🇧 English"
	btnLangKA = "🇬🇪 ქართული"

	placeLineRated      = "%d. %s — %s"
	searchPlaceRated    = "• %s (%s) — %s"
	searchDishLine      = "• %s — %s (%s)"
	userRatingLine      = "• %s%s (%s) — ★%s"
	distanceSuffix      = " · %s"
	placeCardTitle      = "🌯 <b>%s</b>"
	placeCardWhere      = "📍 %s"
	ratingLine          = "★ <b>%s</b> · %d %s"
	fallbackDateLayout  = "02.01.2006"
	dishLine            = "• %s"
	dishCardTitle       = "🍽 <b>%s</b>"
	dishCardPlace       = "🌯 %s"
	reviewLine          = "💬 <b>%s</b> ★%s%s"
	reviewTextPart      = " — %s"
	reviewPhotoTag      = " 📷"
	osmAttribution      = "\n<i>© OpenStreetMap</i>"
	invalidText         = "⚠️ %s"
	btnPlacePrefix      = "🌯 "
	btnDishPrefix       = "🍽 "
	btnCityPrefix       = "🏙 "
	defaultBotUsername  = "shavometrbot"
	deepLinkFormat      = "https://t.me/%s?start=%s_%d"
	shareLinkPrefix     = "https://t.me/share/url?url="
	shareLinkTextParam  = "&text="
	sharePlaceText      = "🌯 %s (%s)"
	sharePlaceRated     = "🌯 %s (%s) — ★%s"
	shareDishText       = "🍽 %s — %s"
	shareCityText       = "🏆 %s"
	btnStylePrimary     = "primary"
	btnStyleDanger      = "danger"
	googleMapsSearchURL = "https://www.google.com/maps/search/?api=1&query="
	wCityHdrFmt         = "🏆 %s"
	listSubSep          = " · "
	dishPriceSep        = " — "
	inlineAddrSep       = ", "
	inlinePlaceIDPrefix = "p_"
	inlineDishIDPrefix  = "d_"
	inlineEmptyResultID = "empty"
	inlineStartSource   = "src_inline"
	inlineStartLinkFmt  = "https://t.me/%s?start=%s"
	inlineTitleRatedFmt = "%s · ★%s"
	ratingBadgeFmt      = "★%s (%d)"
	ratingBadgeFewFmt   = "★%s (%d · %s)"
	numberedDishLine    = "%d. %s"
	pageHeaderSuffix    = " (%d/%d)"
	btnPagePrev         = "‹"
	btnPageNext         = "›"
)

type texts struct {
	welcomeText             string
	deepLinkMenuHint        string
	helpText                string
	commandHelpText         string
	privacyText             string
	askDeleteMeText         string
	deletedMeText           string
	btnDeleteMe             string
	btnConfirmDeleteMe      string
	askNearbyText           string
	cancelledText           string
	botName                 string
	botShortDesc            string
	botDesc                 string
	cmdNearbyDesc           string
	cmdTopDesc              string
	cmdSavedDesc            string
	cmdMeDesc               string
	cmdAddDesc              string
	cmdLangDesc             string
	cmdHelpDesc             string
	searchPlaceholder       string
	phPlaceWhere            string
	phPlaceName             string
	phDishName              string
	phDishPrice             string
	phDishPriceUpdate       string
	phReview                string
	searchTitle             string
	searchPlacesTitle       string
	searchEmptyText         string
	searchPlaceUnrated      string
	btnNearby               string
	btnCities               string
	btnAdd                  string
	btnLang                 string
	btnAddHere              string
	btnSendLocationAgain    string
	btnRate                 string
	btnAddDish              string
	btnUpdatePrice          string
	btnSetPrice             string
	btnAllDishesFmt         string
	btnSavePlace            string
	btnSavedPlace           string
	btnMyRatings            string
	btnPublicNameOn         string
	btnPublicNameOff        string
	btnBackProfile          string
	btnMap                  string
	btnGoogleReviews        string
	btnBack                 string
	btnBackCard             string
	btnBackDishCard         string
	btnCancel               string
	btnAllCities            string
	btnShare                string
	btnOpenInBot            string
	inlineEmptyTitle        string
	inlineEmptyDesc         string
	inlineEmptyMsg          string
	btnReport               string
	btnReportClosed         string
	btnReportDuplicate      string
	btnReportWrongInfo      string
	btnReportInappropriate  string
	btnReview               string
	btnPhoto                string
	btnHide                 string
	btnConfirmHide          string
	btnHideReview           string
	btnMerge                string
	btnModOpenPlace         string
	btnModOpenDish          string
	btnModUnhidePlace       string
	btnDupMatchPrefix       string
	btnDupCreateNew         string
	duplicatePlacesText     string
	dupOpenedText           string
	duplicateDishText       string
	dupDishOpenedText       string
	askLangText             string
	langSavedText           string
	askPlaceWhereText       string
	askPlaceNameText        string
	askDishNameText         string
	askDishPriceText        string
	askUpdateDishPriceText  string
	askRateText             string
	askReviewText           string
	askConfirmCityText      string
	cityMismatchText        string
	rateLimitText           string
	askMergeTargetText      string
	mergeNoTargetsText      string
	addressNotFound         string
	addressNotFoundPickCity string
	rateSavedText           string
	rateDishPrompt          string
	rateDishEmptyPrompt     string
	myScoreLine             string
	reviewSavedText         string
	placeSavedText          string
	dishSavedText           string
	dishPriceUpdatedText    string
	priceUpdatedLine        string
	toastPlaceSaved         string
	toastPlaceUnsaved       string
	savedPlacesTitle        string
	savedPlacesEmpty        string
	pioneerLine             string
	profileText             string
	pubNameOn               string
	pubNameOff              string
	toastPubNameOn          string
	toastPubNameOff         string
	myRatingsTitle          string
	myRatingsEmpty          string
	askReportPlaceText      string
	askReportDishText       string
	reportSavedText         string
	reportAutoHiddenText    string
	askHidePlaceText        string
	askHideDishText         string
	placeHiddenText         string
	placeUnhiddenText       string
	dishHiddenText          string
	reviewHiddenText        string
	placeMergedText         string
	modReportPlaceText      string
	modReportAutoHiddenText string
	modReportDishText       string
	modNewPlaceText         string
	modPhotoPlaceText       string
	modPhotoDishText        string
	unsupportedText         string
	notFoundText            string
	geoFailedText           string
	internalErrorText       string
	errScoreRange           string
	errScoreStep            string
	errPriceFormat          string
	errNameEmpty            string
	errNameTooLong          string
	errAddressEmpty         string
	errAddressTooLong       string
	errQueryTooLong         string
	errDuplicateDish        string
	errReviewEmpty          string
	errReviewTooLong        string
	errInvalidPhoto         string
	errMergeSamePlace       string
	errInvalidReport        string
	invalidInputText        string
	nearbyTitle             string
	nearbyExtTitle          string
	nearbyUnratedHint       string
	nearbyEmptyCity         string
	nearbyEmpty             string
	citiesTitle             string
	citiesEmpty             string
	cityTitle               string
	cityEmpty               string
	cityNoPlaces            string
	noRatings               string
	fewRatings              string
	placeLineUnrated        string
	unratedLine             string
	lastRatedSuffix         string
	dishesTitle             string
	placeDishesTitle        string
	dishesEmpty             string
	reviewsTitle            string
	anonymousAuthor         string
	metersText              string
	kilometersText          string
	wPresetGreat            string
	wPresetOkay             string
	wPresetMeh              string
	wBtnRate                string
	wBtnChange              string
	wSaving                 string
	wSavedPrefix            string
	wNearbyHdr              string
	wNearbyExtHdr           string
	wTabPlaces              string
	wTabDishes              string
	wSortNear               string
	wSortRating             string
	wSortReviews            string
	wListEmpty              string
	wLoading                string
	wOpening                string
	wWaitHint               string
	ratingWords             [3]string
	placeWords              [3]string
}

var locales = map[domain.Lang]texts{
	domain.LangRU: {
		welcomeText: "👋 Привет! Я <b>Шавометр</b> 🌯\n" +
			"Покажу, где шаурма вкуснее\n\n" +
			"📍 Нажми <b>Рядом со мной</b> снизу\n" +
			"🔍 Или напиши название заведения",
		deepLinkMenuHint: "📍 Нажми <b>Рядом со мной</b> снизу — покажу шаурму поблизости",
		helpText:         "Выбери действие в меню снизу, напиши название заведения или отправь геопозицию 📍",
		commandHelpText: "🌯 <b>Справка по Шавометру</b>\n\n" +
			"• <b>Поиск по названию</b> — просто напиши название заведения или блюда в чат\n" +
			"• <b>Инлайн-режим</b> — набери <code>@shavometrbot</code> в любом чате, чтобы поделиться карточкой места или блюда\n" +
			"• /nearby — шаурмичные рядом по геопозиции\n" +
			"• /top — города и лучшие места\n" +
			"• /saved — сохранённые заведения «Хочу попробовать»\n" +
			"• /me — твой профиль, оценки и значок первооткрывателя\n" +
			"• /add — добавить новое заведение\n" +
			"• /lang — сменить язык (RU / EN / KA)\n" +
			"• /privacy — политика данных и удаление аккаунта\n" +
			"• /cancel — отменить текущий шаг\n\n" +
			"Оценки ставятся от 1.0 до 5.0 с шагом 0.1, к оценке можно добавить короткий отзыв и фото.",
		privacyText: "🔒 <b>Политика данных Шавометра</b>\n\n" +
			"<b>Что хранится (сервер в США):</b> твой Telegram ID, имя и username, язык интерфейса, настройка показа твоего имени в отзывах и у первооткрывателя (по умолчанию выключена — подпись «Гость»), дни активности, технические логи событий до ротации, подтверждённые города, последняя отправленная точка, сохранённые заведения, твои оценки, отзывы, <code>file_id</code> фото и жалобы.\n\n" +
			"<b>Что не хранится:</b> история перемещений, номер телефона и файлы фото на нашем сервере.\n\n" +
			"<b>Отзывы и внешние сервисы:</b> отправляя отзыв или фото, ты разрешаешь показывать их в боте (жалобы — через «🚩 Пожаловаться»). Для определения города координаты округляются до ~1 км и без твоего ID передаются в OpenStreetMap Nominatim.\n\n" +
			"<b>Удаление данных:</b> команда /delete_me или кнопка ниже сразу удалит твой профиль, сохранённые места, оценки, отзывы и привязки к фото.",
		askDeleteMeText:    "🗑 Удалить твой профиль, подтверждённые города, оценки, отзывы и фото из бота?\nЭто действие нельзя отменить.",
		deletedMeText:      "✅ Твои данные, оценки и отзывы удалены.",
		btnDeleteMe:        "🗑 Удалить мои данные",
		btnConfirmDeleteMe: "🗑 Да, удалить навсегда",
		askNearbyText:      "📍 Нажми кнопку «Рядом со мной» снизу или отправь геопозицию через 📎",
		cancelledText:      "Отменено",
		botName:            "Шавометр: рейтинг шаурмы",
		botShortDesc:       "Шаурма рядом 🌯 Топ шаурмичных, оценки и цены блюд.",
		botDesc:            "🌯 Где шаурма вкуснее?\nСпроси Шавометр\n\n📍 Найди шаурмичные рядом\n🍽 Узнай, что заказать\n❤️ Добавь любимое место\n⭐️ Поставь свою оценку",
		cmdNearbyDesc:      "Шаурмичные рядом со мной",
		cmdTopDesc:         "Города и топ заведений",
		cmdSavedDesc:       "Сохранённые заведения",
		cmdMeDesc:          "Мой профиль и оценки",
		cmdAddDesc:         "Добавить заведение",
		cmdLangDesc:        "Сменить язык интерфейса",
		cmdHelpDesc:        "Справка и команды",
		searchPlaceholder:  "Название шаурмичной…",
		phPlaceWhere:       "Например: Тбилиси, Руставели 1",
		phPlaceName:        "Например: Шаурма №1",
		phDishName:         "Например: Шаурма классическая",
		phDishPrice:        "Например: 12.50 или -",
		phDishPriceUpdate:  "Например: 12.50",
		phReview:           "Отзыв до 300 символов…",
		searchTitle:        "🔍 <b>Найдено по запросу «%s»</b>",
		searchPlacesTitle:  "\n<b>Заведения:</b>",
		searchEmptyText:    "🔍 По запросу «%s» ничего не нашлось.\nНет в списке? Добавь заведение!",
		searchPlaceUnrated: "• %s (%s) — пока без оценок",

		btnNearby:              "📍 Рядом со мной",
		btnCities:              "🏙 Города",
		btnAdd:                 "➕ Добавить заведение",
		btnLang:                "🌐 Язык",
		btnAddHere:             "➕ Добавить заведение здесь",
		btnSendLocationAgain:   "📍 Отправить геопозицию ещё раз",
		btnRate:                "⭐ Оценить",
		btnAddDish:             "➕ Блюдо",
		btnUpdatePrice:         "💰 Обновить цену",
		btnSetPrice:            "💰 Указать цену",
		btnAllDishesFmt:        "🍽 Все блюда (%d)",
		btnSavePlace:           "🔖 Хочу попробовать",
		btnSavedPlace:          "🔖 В сохранённых ✓",
		btnMyRatings:           "📋 Мои оценки",
		btnPublicNameOn:        "🧭 Показывать моё имя в отзывах и открытиях",
		btnPublicNameOff:       "🙈 Скрыть моё имя в отзывах и открытиях",
		btnBackProfile:         "← В профиль",
		btnMap:                 "🗺 На карте",
		btnGoogleReviews:       "⭐ Отзывы в Google Картах",
		btnBack:                "← К заведению",
		btnBackCard:            "← К карточке",
		btnBackDishCard:        "← К блюду",
		btnCancel:              "✖️ Отмена",
		btnAllCities:           "🏙 Все города",
		btnShare:               "📤 Поделиться",
		btnOpenInBot:           "🌯 Открыть в Шавометре",
		inlineEmptyTitle:       "Ничего не нашлось — добавить заведение",
		inlineEmptyDesc:        "Открой Шавометр, чтобы добавить место или найти рядом",
		inlineEmptyMsg:         "🌯 В <b>Шавометре</b> можно найти лучшую шаурму рядом, посмотреть оценки блюд и добавить своё место!",
		btnReport:              "🚩 Пожаловаться",
		btnReportClosed:        "🔒 Закрылось",
		btnReportDuplicate:     "👯 Дубль",
		btnReportWrongInfo:     "✏️ Неверные данные",
		btnReportInappropriate: "🧹 Неуместный отзыв или фото",
		btnReview:              "💬 Отзыв / фото",
		btnPhoto:               "📷 Фото",
		btnHide:                "🙈 Скрыть",
		btnConfirmHide:         "🙈 Да, скрыть",
		btnHideReview:          "🧹 Скрыть отзыв",
		btnMerge:               "🔀 Объединить",
		btnModOpenPlace:        "🌯 Открыть заведение",
		btnModOpenDish:         "🍽 Открыть блюдо",
		btnModUnhidePlace:      "↩️ Вернуть заведение",
		btnDupMatchPrefix:      "✅ Да, это %s",
		btnDupCreateNew:        "➕ Нет, добавить новое",
		duplicatePlacesText:    "🤔 Похожее место рядом уже может быть в каталоге для «%s».\nЭто одно из них?",
		dupOpenedText:          "Открываю карточку заведения",
		duplicateDishText:      "⚠️ Блюдо «%s» уже есть в этом заведении.\nОткрой его, чтобы поставить оценку, или напиши другое название.",
		dupDishOpenedText:      "Открываю карточку блюда",

		askLangText:   "🌐 Выбери язык интерфейса:",
		langSavedText: "✅ Язык изменён на русский",

		askPlaceWhereText: "Где находится заведение?\n\n" +
			"📎 → <b>Геопозиция</b> — можно выбрать точку на карте или место из списка\n" +
			"или просто напиши адрес, например: <i>Тбилиси, Руставели 1</i>",
		askPlaceNameText:        "📍 %s\n\nКак называется заведение?",
		askDishNameText:         "Какое блюдо добавить в «%s»? Например: <i>Шаурма классическая</i>",
		askDishPriceText:        "Сколько стоит «%s»? Напиши число, например <i>12.50</i>\nНе знаешь — отправь «-»",
		askUpdateDishPriceText:  "Какая сейчас цена у «%s»? Напиши число, например <i>12.50</i>",
		askRateText:             "Оцени «%s» от 1 до 5\nМожно точнее — просто напиши, например <b>4.4</b>",
		askReviewText:           "💬 Напиши короткий отзыв (до 300 символов) или пришли фото шаурмы",
		askConfirmCityText:      "📍 Чтобы ставить оценки в городе <b>%s</b>, один раз отправь геопозицию из любой точки этого города — например, кнопкой «📍 Рядом со мной»",
		cityMismatchText:        "📍 Геопозиция в городе <b>%s</b>, а заведение находится в городе <b>%s</b>.\nОтправь точку из нужного города или нажми «Отмена»",
		rateLimitText:           "⏳ Достигнут дневной лимит оценок. Попробуй завтра",
		askMergeTargetText:      "🔀 С каким заведением объединить «%s»?\nОценки и блюда перенесутся, а дубль скроется",
		mergeNoTargetsText:      "В этом городе пока нет других заведений для объединения",
		addressNotFound:         "Не нашёл такой адрес 🤔 Уточни его или отправь геопозицию через 📎",
		addressNotFoundPickCity: "Не нашёл такой адрес 🤔 Уточни его, отправь геопозицию через 📎 или выбери город:",
		rateSavedText:           "✅ Оценка %s сохранена",
		rateDishPrompt:          "\n🍽 Что пробовал? Оцени блюдо:",
		rateDishEmptyPrompt:     "\n🍽 Добавь блюдо, которое пробовал:",
		myScoreLine:             "⭐ Твоя оценка: <b>%s</b>",
		reviewSavedText:         "✅ Отзыв сохранён",
		placeSavedText:          "✅ Заведение добавлено. Поставь первую оценку!",
		dishSavedText:           "✅ Блюдо добавлено",
		dishPriceUpdatedText:    "✅ Цена блюда обновлена",
		priceUpdatedLine:        "💰 Цена обновлена <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:         "🔖 Добавлено в «Хочу попробовать»",
		toastPlaceUnsaved:       "Убрано из сохранённых",
		savedPlacesTitle:        "🔖 <b>Хочу попробовать</b>",
		savedPlacesEmpty:        "🔖 Список «Хочу попробовать» пока пуст.\nОткрой карточку заведения и нажми «🔖 Хочу попробовать».",
		pioneerLine:             "🧭 Первооткрыватель: <b>%s</b>",
		profileText: "👤 <b>Твой профиль в Шавометре</b>\n\n" +
			"⭐ Поставлено оценок: <b>%d</b>\n" +
			"➕ Добавлено заведений: <b>%d</b>\n" +
			"🏙 Подтверждено городов: <b>%d</b>\n" +
			"🧭 Открыто мест первым: <b>%d</b>\n" +
			"🔖 Хочу попробовать: <b>%d</b>\n\n" +
			"Показ твоего имени в отзывах и у первооткрывателя: <b>%s</b>",
		pubNameOn:               "включено",
		pubNameOff:              "выключено",
		toastPubNameOn:          "🧭 Имя первооткрывателя включено",
		toastPubNameOff:         "🙈 Имя первооткрывателя скрыто",
		myRatingsTitle:          "📋 <b>Твои оценки</b>",
		myRatingsEmpty:          "📋 У тебя пока нет оценок.\nОткрой заведение рядом или в городе и поставь первую оценку!",
		askReportPlaceText:      "🚩 <b>Что не так с «%s»?</b>",
		askReportDishText:       "🚩 <b>Что не так с блюдом «%s»?</b>",
		reportSavedText:         "🚩 Жалоба отправлена модераторам",
		reportAutoHiddenText:    "🚩 Спасибо! Заведение временно скрыто до проверки модератором",
		askHidePlaceText:        "🙈 Скрыть заведение «%s» из каталога?",
		askHideDishText:         "🙈 Скрыть блюдо «%s» из карточки заведения?",
		placeHiddenText:         "🙈 Заведение скрыто",
		placeUnhiddenText:       "↩️ Заведение возвращено в каталог",
		dishHiddenText:          "🙈 Блюдо скрыто",
		reviewHiddenText:        "🧹 Отзыв скрыт",
		placeMergedText:         "🔀 Заведения объединены",
		modReportPlaceText:      "🚩 Жалоба на заведение «%s» (%s) — %s",
		modReportAutoHiddenText: "🙈 Заведение «%s» (%s) автоматически скрыто после 2 жалоб «%s»",
		modReportDishText:       "🚩 Жалоба на блюдо «%s» (%s) — %s",
		modNewPlaceText:         "🆕 Новое заведение «%s» (%s)",
		modPhotoPlaceText:       "📷 Новое фото в отзыве к «%s» (%s)",
		modPhotoDishText:        "📷 Новое фото к блюду «%s» (%s)",
		unsupportedText:         "Эта страна пока не поддерживается 🙏 Мы уже знаем о ней",
		notFoundText:            "Не нашёл — возможно, запись скрыли",
		geoFailedText:           "Не получилось определить город, попробуй ещё раз чуть позже",
		internalErrorText:       "Что-то пошло не так, попробуй ещё раз",
		errScoreRange:           "оценка должна быть числом от 1 до 5",
		errScoreStep:            "после запятой нужна одна цифра, например 4.4",
		errPriceFormat:          "цена должна быть числом, например 14 или 12.50",
		errNameEmpty:            "напиши название",
		errNameTooLong:          "название длиннее 100 символов",
		errAddressEmpty:         "напиши адрес",
		errAddressTooLong:       "адрес длиннее 200 символов",
		errQueryTooLong:         "запрос длиннее 100 символов",
		errDuplicateDish:        "такое блюдо уже есть в этом заведении",
		errReviewEmpty:          "напиши отзыв или отправь фото",
		errReviewTooLong:        "отзыв длиннее 300 символов",
		errInvalidPhoto:         "не удалось принять это фото",
		errMergeSamePlace:       "выбери другое заведение для объединения",
		errInvalidReport:        "выбери причину жалобы кнопкой",
		invalidInputText:        "проверь введённые данные",

		nearbyTitle:       "📍 <b>Рядом с тобой</b>",
		nearbyExtTitle:    "📍 <b>В 3 км пусто — ближайшие в 10 км</b>",
		nearbyUnratedHint: "\n\n💡 Рядом %d %s без оценок. Поставь первую оценку!",
		nearbyEmptyCity:   "📍 <b>%s</b>: рядом пока никто не оценивал шаурму.\nПоставь первую оценку!",
		nearbyEmpty:       "📍 Рядом пока никто не оценивал шаурму.\nПоставь первую оценку!",
		citiesTitle:       "🏙 <b>Города</b>\n\nНа кнопке — число заведений и средняя оценка",
		citiesEmpty:       "🏙 Пока ни одного города.\nОтправь геопозицию или добавь первое заведение!",
		cityTitle:         "🏆 <b>%s</b>",
		cityEmpty:         "🏙 <b>%s</b>: пока нет заведений.\nДобавь первое!",
		cityNoPlaces:      "пока нет заведений",
		noRatings:         "пока без оценок",
		fewRatings:        "мало оценок",
		placeLineUnrated:  "%d. %s — пока без оценок",
		unratedLine:       "☆ пока без оценок",
		lastRatedSuffix:   " · последняя <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:       "\n<b>Блюда:</b>",
		placeDishesTitle:  "🍽 <b>Блюда в «%s»</b>",
		dishesEmpty:       "\nБлюд пока нет — добавь первое",
		reviewsTitle:      "\n<b>Отзывы:</b>",
		anonymousAuthor:   "Гость",
		metersText:        "%d м",
		kilometersText:    "%d.%d км",
		wPresetGreat:      "😍 Отлично",
		wPresetOkay:       "🙂 Нормально",
		wPresetMeh:        "😕 Так себе",
		wBtnRate:          "⭐ Оценить",
		wBtnChange:        "✏️ Изменить",
		wSaving:           "Сохраняю…",
		wSavedPrefix:      "Твоя оценка",
		wNearbyHdr:        "📍 Рядом с тобой",
		wNearbyExtHdr:     "📍 Ближайшие в 10 км",
		wTabPlaces:        "🌯 Заведения",
		wTabDishes:        "🍽 Блюда",
		wSortNear:         "📍 Ближе",
		wSortRating:       "★ Рейтинг",
		wSortReviews:      "🔥 Оценки",
		wListEmpty:        "Пока пусто",
		wLoading:          "Загрузка…",
		wOpening:          "Открываю…",
		wWaitHint:         "Подожди пару секунд…",
		ratingWords:       [3]string{"оценка", "оценки", "оценок"},
		placeWords:        [3]string{"место", "места", "мест"},
	},
	domain.LangEN: {
		welcomeText: "👋 Hi! I'm <b>Shavometr</b> 🌯\n" +
			"I'll show you where shawarma is best\n\n" +
			"📍 Tap <b>Nearby</b> below\n" +
			"🔍 Or type a place name",
		deepLinkMenuHint: "📍 Tap <b>Nearby</b> below to see shawarma spots around you",
		helpText:         "Choose an action below, type a place name, or send your location 📍",
		commandHelpText: "🌯 <b>Shavometr Help</b>\n\n" +
			"• <b>Search by name</b> — type any place or dish name directly in chat\n" +
			"• <b>Inline mode</b> — type <code>@shavometrbot</code> in any chat to share a place or dish card\n" +
			"• /nearby — find shawarma spots near your location\n" +
			"• /top — browse cities and top-rated places\n" +
			"• /saved — your saved \"Want to try\" places\n" +
			"• /me — your profile, ratings, and pioneer badge\n" +
			"• /add — add a new shawarma spot\n" +
			"• /lang — switch language (RU / EN / KA)\n" +
			"• /privacy — privacy policy and data deletion\n" +
			"• /cancel — cancel the current step\n\n" +
			"Rate places and dishes from 1.0 to 5.0 (step 0.1) and attach a short review or photo.",
		privacyText: "🔒 <b>Shavometr Privacy Policy</b>\n\n" +
			"<b>Stored data (server in the USA):</b> your Telegram ID, name and username, interface language, optional name visibility in reviews and pioneer badges (off by default — shown as \"Guest\"), active dates, rotated event logs, confirmed cities, only your latest shared point, saved places, your ratings, reviews, photo <code>file_id</code>s, and reports.\n\n" +
			"<b>Not stored:</b> location history, phone numbers, or raw photo files on our server.\n\n" +
			"<b>Reviews & third parties:</b> submitting a review or photo grants permission to show it in the bot (report issues via \"🚩 Report\"). For city detection, coordinates are rounded to ~1 km and sent without your ID to OpenStreetMap Nominatim.\n\n" +
			"<b>Delete your data:</b> send /delete_me or tap the button below to erase your profile, saved places, ratings, reviews, and photo references.",
		askDeleteMeText:    "🗑 Delete your profile, confirmed cities, ratings, reviews, and photo references?\nThis cannot be undone.",
		deletedMeText:      "✅ Your data, ratings, and reviews have been deleted.",
		btnDeleteMe:        "🗑 Delete my data",
		btnConfirmDeleteMe: "🗑 Yes, delete permanently",
		askNearbyText:      "📍 Tap \"Nearby\" in the bottom menu or send your location via 📎",
		cancelledText:      "Cancelled",
		botName:            "Shavometr: Shawarma Ratings",
		botShortDesc:       "Shawarma nearby 🌯 Top shawarma spots in Tbilisi & beyond, dish ratings and prices.",
		botDesc:            "🌯 Where is the best shawarma? Ask Shavometr. Find shawarma spots nearby in Tbilisi and other cities, check ratings and prices, add your favorite place and leave a score.",
		cmdNearbyDesc:      "Shawarma spots nearby",
		cmdTopDesc:         "Cities and top places",
		cmdSavedDesc:       "Want to try list",
		cmdMeDesc:          "My profile and ratings",
		cmdAddDesc:         "Add a new place",
		cmdLangDesc:        "Switch interface language",
		cmdHelpDesc:        "Help and commands",
		searchPlaceholder:  "Shawarma spot or dish…",
		phPlaceWhere:       "e.g. Tbilisi, Rustaveli 1",
		phPlaceName:        "e.g. Shawarma #1",
		phDishName:         "e.g. Classic shawarma",
		phDishPrice:        "e.g. 12.50 or -",
		phDishPriceUpdate:  "e.g. 12.50",
		phReview:           "Short review up to 300 chars…",
		searchTitle:        "🔍 <b>Results for \"%s\"</b>",
		searchPlacesTitle:  "\n<b>Places:</b>",
		searchEmptyText:    "🔍 Nothing found for \"%s\".\nDidn't find it? Add the place!",
		searchPlaceUnrated: "• %s (%s) — no ratings yet",

		btnNearby:              "📍 Nearby",
		btnCities:              "🏙 Cities",
		btnAdd:                 "➕ Add place",
		btnLang:                "🌐 Language",
		btnAddHere:             "➕ Add place here",
		btnSendLocationAgain:   "📍 Send location again",
		btnRate:                "⭐ Rate",
		btnAddDish:             "➕ Dish",
		btnUpdatePrice:         "💰 Update price",
		btnSetPrice:            "💰 Add price",
		btnAllDishesFmt:        "🍽 All dishes (%d)",
		btnSavePlace:           "🔖 Want to try",
		btnSavedPlace:          "🔖 In Want to try ✓",
		btnMyRatings:           "📋 My ratings",
		btnPublicNameOn:        "🧭 Show my name in reviews & discoveries",
		btnPublicNameOff:       "🙈 Hide my name in reviews & discoveries",
		btnBackProfile:         "← Back to profile",
		btnMap:                 "🗺 On map",
		btnGoogleReviews:       "⭐ Google Maps reviews",
		btnBack:                "← Back to place",
		btnBackCard:            "← To card",
		btnBackDishCard:        "← To dish",
		btnCancel:              "✖️ Cancel",
		btnAllCities:           "🏙 All cities",
		btnShare:               "📤 Share",
		btnOpenInBot:           "🌯 Open in Shavometr",
		inlineEmptyTitle:       "Nothing found — add a place",
		inlineEmptyDesc:        "Open Shavometr to add a spot or search nearby",
		inlineEmptyMsg:         "🌯 Find the best shawarma nearby, check dish ratings, and add your favorite spots in <b>Shavometr</b>!",
		btnReport:              "🚩 Report",
		btnReportClosed:        "🔒 Permanently closed",
		btnReportDuplicate:     "👯 Duplicate",
		btnReportWrongInfo:     "✏️ Wrong info",
		btnReportInappropriate: "🧹 Inappropriate review or photo",
		btnReview:              "💬 Review / photo",
		btnPhoto:               "📷 Photo",
		btnHide:                "🙈 Hide",
		btnConfirmHide:         "🙈 Yes, hide",
		btnHideReview:          "🧹 Hide review",
		btnMerge:               "🔀 Merge",
		btnModOpenPlace:        "🌯 Open place",
		btnModOpenDish:         "🍽 Open dish",
		btnModUnhidePlace:      "↩️ Restore place",
		btnDupMatchPrefix:      "✅ Yes, %s",
		btnDupCreateNew:        "➕ No, add as new",
		duplicatePlacesText:    "🤔 A similar spot nearby may already exist for \"%s\".\nIs it one of these?",
		dupOpenedText:          "Opening place card",
		duplicateDishText:      "⚠️ \"%s\" already exists at this place.\nOpen it to leave a rating, or type another dish name.",
		dupDishOpenedText:      "Opening dish card",

		askLangText:   "🌐 Choose your language:",
		langSavedText: "✅ Language switched to English",

		askPlaceWhereText: "Where is the place located?\n\n" +
			"📎 → <b>Location</b> — pick a point on the map or a venue from the list\n" +
			"or type the address, for example: <i>Tbilisi, Rustaveli 1</i>",
		askPlaceNameText:        "📍 %s\n\nWhat is the name of the place?",
		askDishNameText:         "Which dish to add to \"%s\"? For example: <i>Classic shawarma</i>",
		askDishPriceText:        "How much does \"%s\" cost? Enter a number, e.g. <i>12.50</i>\nIf unknown, send \"-\"",
		askUpdateDishPriceText:  "What is the current price of \"%s\"? Enter a number, e.g. <i>12.50</i>",
		askRateText:             "Rate \"%s\" from 1 to 5\nFor a precise score, just type it, e.g. <b>4.4</b>",
		askReviewText:           "💬 Write a short review (up to 300 characters) or send a photo of the shawarma",
		askConfirmCityText:      "📍 To rate places in <b>%s</b>, share your location once from anywhere in this city — for example via \"📍 Nearby\"",
		cityMismatchText:        "📍 Your location is in <b>%s</b>, while the place is in <b>%s</b>.\nSend a location from that city or tap \"Cancel\"",
		rateLimitText:           "⏳ Daily rating limit reached. Please try again tomorrow",
		askMergeTargetText:      "🔀 Merge \"%s\" into which place?\nRatings and dishes will be moved and the duplicate hidden",
		mergeNoTargetsText:      "No other places in this city to merge with",
		addressNotFound:         "Couldn't find that address 🤔 Try refining it or send a location via 📎",
		addressNotFoundPickCity: "Couldn't find that address 🤔 Try refining it, send a location via 📎, or choose a city:",
		rateSavedText:           "✅ Rating %s saved",
		rateDishPrompt:          "\n🍽 What did you order? Rate a dish:",
		rateDishEmptyPrompt:     "\n🍽 Add the dish you tried:",
		myScoreLine:             "⭐ Your rating: <b>%s</b>",
		reviewSavedText:         "✅ Review saved",
		placeSavedText:          "✅ Place added. Leave the first rating!",
		dishSavedText:           "✅ Dish added",
		dishPriceUpdatedText:    "✅ Dish price updated",
		priceUpdatedLine:        "💰 Price updated <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:         "🔖 Added to Want to try",
		toastPlaceUnsaved:       "Removed from Want to try",
		savedPlacesTitle:        "🔖 <b>Want to try</b>",
		savedPlacesEmpty:        "🔖 Your \"Want to try\" list is empty.\nOpen any place card and tap \"🔖 Want to try\".",
		pioneerLine:             "🧭 Pioneer: <b>%s</b>",
		profileText: "👤 <b>Your Shavometr Profile</b>\n\n" +
			"⭐ Ratings given: <b>%d</b>\n" +
			"➕ Places added: <b>%d</b>\n" +
			"🏙 Confirmed cities: <b>%d</b>\n" +
			"🧭 Pioneered places: <b>%d</b>\n" +
			"🔖 Want to try: <b>%d</b>\n\n" +
			"Show your name in reviews and as a pioneer: <b>%s</b>",
		pubNameOn:               "on",
		pubNameOff:              "off",
		toastPubNameOn:          "🧭 Pioneer name enabled",
		toastPubNameOff:         "🙈 Pioneer name hidden",
		myRatingsTitle:          "📋 <b>Your ratings</b>",
		myRatingsEmpty:          "📋 You haven't rated anything yet.\nOpen a spot nearby or in your city to leave your first score!",
		askReportPlaceText:      "🚩 <b>What's wrong with \"%s\"?</b>",
		askReportDishText:       "🚩 <b>What's wrong with dish \"%s\"?</b>",
		reportSavedText:         "🚩 Report sent to moderators",
		reportAutoHiddenText:    "🚩 Thanks! The place has been temporarily hidden pending moderator review",
		askHidePlaceText:        "🙈 Hide place \"%s\" from the catalog?",
		askHideDishText:         "🙈 Hide dish \"%s\" from this place?",
		placeHiddenText:         "🙈 Place hidden",
		placeUnhiddenText:       "↩️ Place restored to catalog",
		dishHiddenText:          "🙈 Dish hidden",
		reviewHiddenText:        "🧹 Review hidden",
		placeMergedText:         "🔀 Places merged",
		modReportPlaceText:      "🚩 Report on place \"%s\" (%s) — %s",
		modReportAutoHiddenText: "🙈 Place \"%s\" (%s) auto-hidden after 2 \"%s\" reports",
		modReportDishText:       "🚩 Report on dish \"%s\" (%s) — %s",
		modNewPlaceText:         "🆕 New place \"%s\" (%s)",
		modPhotoPlaceText:       "📷 New review photo on \"%s\" (%s)",
		modPhotoDishText:        "📷 New review photo on dish \"%s\" (%s)",
		unsupportedText:         "This country is not supported yet 🙏 We're already aware of it",
		notFoundText:            "Not found — it may have been hidden",
		geoFailedText:           "Couldn't detect the city, please try again in a moment",
		internalErrorText:       "Something went wrong, please try again",
		errScoreRange:           "Score must be a number from 1 to 5",
		errScoreStep:            "Use one decimal digit, e.g. 4.4",
		errPriceFormat:          "Price must be a number, e.g. 14 or 12.50",
		errNameEmpty:            "Please enter a name",
		errNameTooLong:          "Name must be up to 100 characters",
		errAddressEmpty:         "Please enter an address",
		errAddressTooLong:       "Address must be up to 200 characters",
		errQueryTooLong:         "Search query must be up to 100 characters",
		errDuplicateDish:        "This dish already exists at this place",
		errReviewEmpty:          "Write a review or send a photo",
		errReviewTooLong:        "Review must be up to 300 characters",
		errInvalidPhoto:         "Invalid photo",
		errMergeSamePlace:       "Choose a different place to merge with",
		errInvalidReport:        "Please select a report reason",
		invalidInputText:        "Please check your input",

		nearbyTitle:       "📍 <b>Near you</b>",
		nearbyExtTitle:    "📍 <b>Nothing within 3 km — nearest within 10 km</b>",
		nearbyUnratedHint: "\n\n💡 %d %s nearby without ratings. Leave the first rating!",
		nearbyEmptyCity:   "📍 <b>%s</b>: no shawarma rated nearby yet.\nBe the first!",
		nearbyEmpty:       "📍 No shawarma rated nearby yet.\nBe the first!",
		citiesTitle:       "🏙 <b>Cities</b>\n\nEach button shows places count and average score",
		citiesEmpty:       "🏙 No cities yet.\nShare your location or add the first place!",
		cityTitle:         "🏆 <b>%s</b>",
		cityEmpty:         "🏙 <b>%s</b>: no places yet.\nBe the first!",
		cityNoPlaces:      "no places yet",
		noRatings:         "no ratings yet",
		fewRatings:        "few ratings",
		placeLineUnrated:  "%d. %s — no ratings yet",
		unratedLine:       "☆ no ratings yet",
		lastRatedSuffix:   " · last <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:       "\n<b>Dishes:</b>",
		placeDishesTitle:  "🍽 <b>Dishes at \"%s\"</b>",
		dishesEmpty:       "\nNo dishes yet — add the first one",
		reviewsTitle:      "\n<b>Reviews:</b>",
		anonymousAuthor:   "Guest",
		metersText:        "%d m",
		kilometersText:    "%d.%d km",
		wPresetGreat:      "😍 Great",
		wPresetOkay:       "🙂 Okay",
		wPresetMeh:        "😕 Meh",
		wBtnRate:          "⭐ Rate",
		wBtnChange:        "✏️ Change",
		wSaving:           "Saving…",
		wSavedPrefix:      "Your rating",
		wNearbyHdr:        "📍 Near you",
		wNearbyExtHdr:     "📍 Within 10 km",
		wTabPlaces:        "🌯 Places",
		wTabDishes:        "🍽 Dishes",
		wSortNear:         "📍 Closer",
		wSortRating:       "★ Rating",
		wSortReviews:      "🔥 Reviews",
		wListEmpty:        "Nothing yet",
		wLoading:          "Loading…",
		wOpening:          "Opening…",
		wWaitHint:         "Wait a moment…",
		ratingWords:       [3]string{"rating", "ratings", "ratings"},
		placeWords:        [3]string{"place", "places", "places"},
	},
	domain.LangKA: {
		welcomeText: "👋 გამარჯობა! მე ვარ <b>შავომეტრი</b> 🌯\n" +
			"გაჩვენებთ, სად არის უკეთესი შაურმა\n\n" +
			"📍 დააჭირეთ <b>ჩემთან ახლოს</b> ქვემოთ\n" +
			"🔍 ან მოგვწერეთ ობიექტის სახელი",
		deepLinkMenuHint: "📍 დააჭირეთ <b>ჩემთან ახლოს</b> ქვემოთ ახლომდებარე შაურმის სანახავად",
		helpText:         "აირჩიეთ მოქმედება ქვედა მენიუში, მოგვწერეთ სახელი ან გაგზავნეთ მდებარეობა 📍",
		commandHelpText: "🌯 <b>შავომეტრის დახმარება</b>\n\n" +
			"• <b>ძებნა სახელით</b> — უბრალოდ მოგვწერეთ ობიექტის ან კერძის სახელი ჩატში\n" +
			"• <b>ინლაინ რეჟიმი</b> — აკრიფეთ <code>@shavometrbot</code> ნებისმიერ ჩატში ბარათის გასაზიარებლად\n" +
			"• /nearby — საშაურმეები ახლოს მდებარეობით\n" +
			"• /top — ქალაქები და საუკეთესო ობიექტები\n" +
			"• /saved — შენახული ობიექტები «მინდა გავსინჯო»\n" +
			"• /me — ჩემი პროფილი და შეფასებები\n" +
			"• /add — ახალი ობიექტის დამატება\n" +
			"• /lang — ენის შეცვლა (RU / EN / KA)\n" +
			"• /privacy — მონაცემთა პოლიტიკა და წაშლა\n" +
			"• /cancel — მიმდინარე ნაბიჯის გაუქმება\n\n" +
			"შეფასება იწერება 1.0-დან 5.0-მდე (0.1 ბიჯით), შეგიძლიათ დაურთოთ მოკლე მიმოხილვა და ფოტო.",
		privacyText: "🔒 <b>შავომეტრის მონაცემთა პოლიტიკა</b>\n\n" +
			"<b>რას ვინახავთ (სერვერი აშშ-ში):</b> თქვენს Telegram ID-ს, სახელსა და username-ს, ენას, მიმოხილვებსა და პირველაღმომჩენში სახელის ჩვენების პარამეტრს (ნაგულისხმევად გამორთულია — «სტუმარი»), აქტივობის თარიღებს, როტირებად ტექნიკურ ლოგებს, დადასტურებულ ქალაქებს, ბოლოს გაგზავნილ წერტილს, შენახულ ობიექტებს, შეფასებებს, მიმოხილვებს, ფოტოს <code>file_id</code>-ებს და საჩივრებს.\n\n" +
			"<b>რას არ ვინახავთ:</b> გადაადგილების ისტორიას, ტელეფონის ნომერს და ფოტოფაილებს ჩვენს სერვერზე.\n\n" +
			"<b>მიმოხილვები და გარე სერვისები:</b> მიმოხილვის ან ფოტოს გაგზავნით რთავთ ნებას მის ბოტში ჩვენებაზე (საჩივარი — «🚩 გასაჩივრება»). ქალაქის განსაზღვრისთვის კოორდინატები მრგვალდება ~1 კმ-მდე და ID-ის გარეშე იგზავნება OpenStreetMap Nominatim-ში.\n\n" +
			"<b>მონაცემების წაშლა:</b> ბრძანება /delete_me ან ქვედა ღილაკი მაშინვე წაშლის თქვენს პროფილს, შენახულ ობიექტებს, შეფასებებსა და მიმოხილვებს.",
		askDeleteMeText:    "🗑 წავშალოთ თქვენი პროფილი, დადასტურებული ქალაქები, შეფასებები, მიმოხილვები და ფოტოები?\nეს მოქმედება შეუქცევადია.",
		deletedMeText:      "✅ თქვენი მონაცემები, შეფასებები და მიმოხილვები წაშლილია.",
		btnDeleteMe:        "🗑 ჩემი მონაცემების წაშლა",
		btnConfirmDeleteMe: "🗑 დიახ, წაშლა სამუდამოდ",
		askNearbyText:      "📍 დააჭირეთ ღილაკს «ჩემთან ახლოს» ქვემოთ ან გაგზავნეთ მდებარეობა 📎-ით",
		cancelledText:      "გაუქმებულია",
		botName:            "შავომეტრი: შაურმის რეიტინგი",
		botShortDesc:       "შაურმა ახლოს 🌯 თბილისის და სხვა ქალაქების ტოპ საშაურმეები, შეფასებები და ფასები.",
		botDesc:            "🌯 სად არის ყველაზე გემრიელი შაურმა? ჰკითხე შავომეტრს. იპოვე საშაურმეები ახლოს თბილისსა და სხვა ქალაქებში, ნახე შეფასებები და ფასები, დაამატე საყვარელი ადგილი და შეაფასე.",
		cmdNearbyDesc:      "საშაურმეები ჩემთან ახლოს",
		cmdTopDesc:         "ქალაქები და ტოპ ობიექტები",
		cmdSavedDesc:       "შენახული ობიექტები",
		cmdMeDesc:          "ჩემი პროფილი და შეფასებები",
		cmdAddDesc:         "ობიექტის დამატება",
		cmdLangDesc:        "ინტერფეისის ენის შეცვლა",
		cmdHelpDesc:        "დახმარება და ბრძანებები",
		searchPlaceholder:  "საშაურმის სახელი…",
		phPlaceWhere:       "მაგ.: თბილისი, რუსთაველის 1",
		phPlaceName:        "მაგ.: შაურმა №1",
		phDishName:         "მაგ.: კლასიკური შაურმა",
		phDishPrice:        "მაგ.: 12.50 ან -",
		phDishPriceUpdate:  "მაგ.: 12.50",
		phReview:           "მიმოხილვა 300 სიმბოლომდე…",
		searchTitle:        "🔍 <b>ნაპოვნია «%s»-ით</b>",
		searchPlacesTitle:  "\n<b>ობიექტები:</b>",
		searchEmptyText:    "🔍 «%s»-ით ვერაფერი მოიძებნა.\nვერ იპოვეთ? დაამატეთ ობიექტი!",
		searchPlaceUnrated: "• %s (%s) — ჯერ შეფასების გარეშე",

		btnNearby:              "📍 ჩემთან ახლოს",
		btnCities:              "🏙 ქალაქები",
		btnAdd:                 "➕ ობიექტის დამატება",
		btnLang:                "🌐 ენა",
		btnAddHere:             "➕ ობიექტის დამატება აქ",
		btnSendLocationAgain:   "📍 მდებარეობის ხელახლა გაგზავნა",
		btnRate:                "⭐ შეფასება",
		btnAddDish:             "➕ კერძი",
		btnUpdatePrice:         "💰 ფასის განახლება",
		btnSetPrice:            "💰 ფასის მითითება",
		btnAllDishesFmt:        "🍽 ყველა კერძი (%d)",
		btnSavePlace:           "🔖 მინდა გავსინჯო",
		btnSavedPlace:          "🔖 შენახულია ✓",
		btnMyRatings:           "📋 ჩემი შეფასებები",
		btnPublicNameOn:        "🧭 ჩემი სახელის ჩვენება ბარათზე",
		btnPublicNameOff:       "🙈 ჩემი სახელის დამალვა",
		btnBackProfile:         "← პროფილზე",
		btnMap:                 "🗺 რუკაზე",
		btnGoogleReviews:       "⭐ Google Maps მიმოხილვები",
		btnBack:                "← ობიექტზე",
		btnBackCard:            "← ბარათზე",
		btnBackDishCard:        "← კერძზე",
		btnCancel:              "✖️ გაუქმება",
		btnAllCities:           "🏙 ყველა ქალაქი",
		btnShare:               "📤 გაზიარება",
		btnOpenInBot:           "🌯 გახსნა შავომეტრში",
		inlineEmptyTitle:       "ვერაფერი მოიძებნა — ობიექტის დამატება",
		inlineEmptyDesc:        "გახსენით შავომეტრი ობიექტის დასამატებლად",
		inlineEmptyMsg:         "🌯 იპოვეთ საუკეთესო შაურმა ახლოს, ნახეთ კერძების შეფასებები და დაამატეთ ადგილი <b>შავომეტრში</b>!",
		btnReport:              "🚩 გასაჩივრება",
		btnReportClosed:        "🔒 დაიხურა",
		btnReportDuplicate:     "👯 დუბლი",
		btnReportWrongInfo:     "✏️ არასწორი მონაცემები",
		btnReportInappropriate: "🧹 შეუსაბამო მიმოხილვა ან ფოტო",
		btnReview:              "💬 მიმოხილვა / ფოტო",
		btnPhoto:               "📷 ფოტო",
		btnHide:                "🙈 დამალვა",
		btnConfirmHide:         "🙈 დიახ, დამალვა",
		btnHideReview:          "🧹 მიმოხილვის დამალვა",
		btnMerge:               "🔀 გაერთიანება",
		btnModOpenPlace:        "🌯 ობიექტის გახსნა",
		btnModOpenDish:         "🍽 კერძის გახსნა",
		btnModUnhidePlace:      "↩️ ობიექტის დაბრუნება",
		btnDupMatchPrefix:      "✅ დიახ, %s",
		btnDupCreateNew:        "➕ არა, ახლის დამატება",
		duplicatePlacesText:    "🤔 მსგავსი ადგილი ახლოს უკვე შეიძლება იყოს «%s»-ისთვის.\nეს ერთ-ერთი მათგანია?",
		dupOpenedText:          "ვხსნი ობიექტის ბარათს",
		duplicateDishText:      "⚠️ კერძი «%s» აქ უკვე დამატებულია.\nგახსენით შესაფასებლად ან დაწერეთ სხვა სახელი.",
		dupDishOpenedText:      "ვხსნი კერძის ბარათს",

		askLangText:   "🌐 აირჩიეთ ინტერფეისის ენა:",
		langSavedText: "✅ ენა შეიცვალა ქართულზე",

		askPlaceWhereText: "სად მდებარეობს ობიექტი?\n\n" +
			"📎 → <b>მდებარეობა</b> — აირჩიეთ წერტილი რუკაზე\n" +
			"ან მოგვწერეთ მისამართი, მაგალითად: <i>თბილისი, რუსთაველის 1</i>",
		askPlaceNameText:        "📍 %s\n\nრა ჰქვია ობიექტს?",
		askDishNameText:         "რომელი კერძი დავამატოთ «%s»-ში? მაგალითად: <i>კლასიკური შაურმა</i>",
		askDishPriceText:        "რა ღირს «%s»? დაწერეთ რიცხვი, მაგალითად <i>12.50</i>\nთუ არ იცით — გაგზავნეთ «-»",
		askUpdateDishPriceText:  "რა ღირს ახლა «%s»? დაწერეთ რიცხვი, მაგალითად <i>12.50</i>",
		askRateText:             "შეაფასეთ «%s» 1-დან 5-მდე\nუფრო ზუსტად — უბრალოდ მოგვწერეთ, მაგალითად <b>4.4</b>",
		askReviewText:           "💬 დაწერეთ მოკლე მიმოხილვა (300 სიმბოლომდე) ან გამოგზავნეთ შაურმის ფოტო",
		askConfirmCityText:      "📍 ქალაქ <b>%s</b>-ში შესაფასებლად ერთხელ გაგზავნეთ მდებარეობა ამ ქალაქის ნებისმიერი წერტილიდან — მაგალითად ღილაკით «📍 ჩემთან ახლოს»",
		cityMismatchText:        "📍 მდებარეობა არის ქალაქში <b>%s</b>, ხოლო ობიექტი მდებარეობს ქალაქში <b>%s</b>.\nგაგზავნეთ წერტილი საჭირო ქალაქიდან ან დააჭირეთ «გაუქმება»",
		rateLimitText:           "⏳ შეფასებების დღიური ლიმიტი ამოიწურა. სცადეთ ხვალ",
		askMergeTargetText:      "🔀 რომელ ობიექტთან გავაერთიანოთ «%s»?\nშეფასებები და კერძები გადავა, დუბლი დაიმალება",
		mergeNoTargetsText:      "ამ ქალაქში გასაერთიანებელი სხვა ობიექტები არ არის",
		addressNotFound:         "მისამართი ვერ მოიძებნა 🤔 დააზუსტეთ ან გაგზავნეთ მდებარეობა 📎-ით",
		addressNotFoundPickCity: "მისამართი ვერ მოიძებნა 🤔 დააზუსტეთ, გაგზავნეთ მდებარეობა 📎-ით ან აირჩიეთ ქალაქი:",
		rateSavedText:           "✅ შეფასება %s შენახულია",
		rateDishPrompt:          "\n🍽 რა გასინჯეთ? შეაფასეთ კერძი:",
		rateDishEmptyPrompt:     "\n🍽 დაამატეთ კერძი, რომელიც გასინჯეთ:",
		myScoreLine:             "⭐ თქვენი შეფასება: <b>%s</b>",
		reviewSavedText:         "✅ მიმოხილვა შენახულია",
		placeSavedText:          "✅ ობიექტი დამატებულია. დაწერეთ პირველი შეფასება!",
		dishSavedText:           "✅ კერძი დამატებულია",
		dishPriceUpdatedText:    "✅ კერძის ფასი განახლდა",
		priceUpdatedLine:        "💰 ფასი განახლდა <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:         "🔖 დაემატა შენახულებში",
		toastPlaceUnsaved:       "წაიშალა შენახულებიდან",
		savedPlacesTitle:        "🔖 <b>მინდა გავსინჯო</b>",
		savedPlacesEmpty:        "🔖 შენახული ობიექტების სია ჯერ ცარიელია.\nგახსენით ნებისმიერი ობიექტის ბარათი და დააჭირეთ «🔖 მინდა გავსინჯო».",
		pioneerLine:             "🧭 პირველაღმომჩენი: <b>%s</b>",
		profileText: "👤 <b>თქვენი პროფილი შავომეტრში</b>\n\n" +
			"⭐ შეფასებები: <b>%d</b>\n" +
			"➕ დამატებული ობიექტები: <b>%d</b>\n" +
			"🏙 დადასტურებული ქალაქები: <b>%d</b>\n" +
			"🧭 პირველი შეფასება: <b>%d</b>\n" +
			"🔖 შენახული: <b>%d</b>\n\n" +
			"სახელის ჩვენება მიმოხილვებსა და პირველაღმომჩენში: <b>%s</b>",
		pubNameOn:               "ჩართულია",
		pubNameOff:              "გამორთულია",
		toastPubNameOn:          "🧭 სახელის ჩვენება ჩართულია",
		toastPubNameOff:         "🙈 სახელის ჩვენება გამორთულია",
		myRatingsTitle:          "📋 <b>თქვენი შეფასებები</b>",
		myRatingsEmpty:          "📋 თქვენ ჯერ არ გაქვთ შეფასებები.\nგახსენით ობიექტი და დაწერეთ პირველი შეფასება!",
		askReportPlaceText:      "🚩 <b>რა პრობლემაა «%s»-ზე?</b>",
		askReportDishText:       "🚩 <b>რა პრობლემაა კერძზე «%s»?</b>",
		reportSavedText:         "🚩 საჩივარი გაეგზავნა მოდერატორებს",
		reportAutoHiddenText:    "🚩 გმადლობთ! ობიექტი დროებით დაიმალა მოდერატორის შემოწმებამდე",
		askHidePlaceText:        "🙈 დავმალოთ ობიექტი «%s» კატალოგიდან?",
		askHideDishText:         "🙈 დავმალოთ კერძი «%s» ობიექტის ბარათიდან?",
		placeHiddenText:         "🙈 ობიექტი დამალულია",
		placeUnhiddenText:       "↩️ ობიექტი დაბრუნდა კატალოგში",
		dishHiddenText:          "🙈 კერძი დამალულია",
		reviewHiddenText:        "🧹 მიმოხილვა დამალულია",
		placeMergedText:         "🔀 ობიექტები გაერთიანდა",
		modReportPlaceText:      "🚩 საჩივარი ობიექტზე «%s» (%s) — %s",
		modReportAutoHiddenText: "🙈 ობიექტი «%s» (%s) ავტომატურად დაიმალა 2 საჩივრის შემდეგ («%s»)",
		modReportDishText:       "🚩 საჩივარი კერძზე «%s» (%s) — %s",
		modNewPlaceText:         "🆕 ახალი ობიექტი «%s» (%s)",
		modPhotoPlaceText:       "📷 ახალი ფოტო ობიექტზე «%s» (%s)",
		modPhotoDishText:        "📷 ახალი ფოტო კერძზე «%s» (%s)",
		unsupportedText:         "ეს ქვეყანა ჯერ არ არის მხარდაჭერილი 🙏 უკვე ვიცით მის შესახებ",
		notFoundText:            "ვერ მოიძებნა — შესაძლოა ჩანაწერი დაიმალა",
		geoFailedText:           "ქალაქის განსაზღვრა ვერ მოხერხდა, სცადეთ მოგვიანებით",
		internalErrorText:       "დაფიქსირდა შეცდომა, სცადეთ თავიდან",
		errScoreRange:           "შეფასება უნდა იყოს რიცხვი 1-დან 5-მდე",
		errScoreStep:            "მძიმის შემდეგ ერთი ციფრი დაწერეთ, მაგ. 4.4",
		errPriceFormat:          "ფასი უნდა იყოს რიცხვი, მაგალითად 14 ან 12.50",
		errNameEmpty:            "შეიყვანეთ დასახელება",
		errNameTooLong:          "დასახელება 100 სიმბოლომდე უნდა იყოს",
		errAddressEmpty:         "შეიყვანეთ მისამართი",
		errAddressTooLong:       "მისამართი 200 სიმბოლომდე უნდა იყოს",
		errQueryTooLong:         "საძიებო მოთხოვნა 100 სიმბოლომდე უნდა იყოს",
		errDuplicateDish:        "ასეთი კერძი აქ უკვე დამატებულია",
		errReviewEmpty:          "დაწერეთ მიმოხილვა ან გამოგზავნეთ ფოტო",
		errReviewTooLong:        "მიმოხილვა 300 სიმბოლომდე უნდა იყოს",
		errInvalidPhoto:         "ფოტოს მიღება ვერ მოხერხდა",
		errMergeSamePlace:       "აირჩიეთ სხვა ობიექტი გასაერთიანებლად",
		errInvalidReport:        "აირჩიეთ საჩივრის მიზეზი ღილაკით",
		invalidInputText:        "შეამოწმეთ შეყვანილი მონაცემები",

		nearbyTitle:       "📍 <b>თქვენთან ახლოს</b>",
		nearbyExtTitle:    "📍 <b>3 კმ-ში ცარიელია — უახლოესი 10 კმ-ში</b>",
		nearbyUnratedHint: "\n\n💡 ახლოს %d %s შეფასების გარეშეა. დაწერეთ პირველი შეფასება!",
		nearbyEmptyCity:   "📍 <b>%s</b>: ახლოს შაურმა ჯერ არავის შეუფასებია.\nიყავით პირველი!",
		nearbyEmpty:       "📍 ახლოს შაურმა ჯერ არავის შეუფასებია.\nიყავით პირველი!",
		citiesTitle:       "🏙 <b>ქალაქები</b>\n\nღილაკზე — ობიექტების რაოდენობა და საშუალო შეფასება",
		citiesEmpty:       "🏙 ჯერ არცერთი ქალაქი არ არის.\nგაგზავნეთ მდებარეობა ან დაამატეთ პირველი ობიექტი!",
		cityTitle:         "🏆 <b>%s</b>",
		cityEmpty:         "🏙 <b>%s</b>: ჯერ არ არის ობიექტები.\nიყავით პირველი!",
		cityNoPlaces:      "ჯერ არ არის ობიექტები",
		noRatings:         "ჯერ შეფასების გარეშე",
		fewRatings:        "ცოტა შეფასება",
		placeLineUnrated:  "%d. %s — ჯერ შეფასების გარეშე",
		unratedLine:       "☆ ჯერ შეფასების გარეშე",
		lastRatedSuffix:   " · ბოლო <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:       "\n<b>კერძები:</b>",
		placeDishesTitle:  "🍽 <b>კერძები «%s»-ში</b>",
		dishesEmpty:       "\nკერძები ჯერ არ არის — დაამატეთ პირველი",
		reviewsTitle:      "\n<b>მიმოხილვები:</b>",
		anonymousAuthor:   "სტუმარი",
		metersText:        "%d მ",
		kilometersText:    "%d.%d კმ",
		wPresetGreat:      "😍 შესანიშნავი",
		wPresetOkay:       "🙂 ნორმალური",
		wPresetMeh:        "😕 ისე რა",
		wBtnRate:          "⭐ შეფასება",
		wBtnChange:        "✏️ შეცვლა",
		wSaving:           "ინახება…",
		wSavedPrefix:      "თქვენი შეფასება",
		wNearbyHdr:        "📍 თქვენთან ახლოს",
		wNearbyExtHdr:     "📍 უახლოესი 10 კმ-ში",
		wTabPlaces:        "🌯 ობიექტები",
		wTabDishes:        "🍽 კერძები",
		wSortNear:         "📍 ახლოს",
		wSortRating:       "★ რეიტინგი",
		wSortReviews:      "🔥 შეფასებები",
		wListEmpty:        "ჯერ ცარიელია",
		wLoading:          "იტვირთება…",
		wOpening:          "იხსნება…",
		wWaitHint:         "მოიცადეთ…",
		ratingWords:       [3]string{"შეფასება", "შეფასება", "შეფასება"},
		placeWords:        [3]string{"ადგილი", "ადგილი", "ადგილი"},
	},
}

func tr(lang domain.Lang) texts {
	if t, ok := locales[lang]; ok {
		return t
	}
	return locales[domain.LangRU]
}

func isCitiesButton(text string) bool {
	for _, t := range locales {
		if text == t.btnCities {
			return true
		}
	}
	return false
}

func isAddButton(text string) bool {
	for _, t := range locales {
		if text == t.btnAdd {
			return true
		}
	}
	return false
}

func isLangButton(text string) bool {
	for _, t := range locales {
		if text == t.btnLang {
			return true
		}
	}
	return false
}

func isCancelButton(text string) bool {
	for _, t := range locales {
		if text == t.btnCancel {
			return true
		}
	}
	return false
}
