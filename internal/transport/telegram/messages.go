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
		"Оценки: виджет %d · кнопки %d\n" +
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
	topAuthorLine       = "%d. <b>%s</b>%s · ⭐ %d"
	badgeLabelFmt       = "%s %s"
	badgeIconsSuffixFmt = " %s"
	distanceSuffix      = " · %s"
	placeCardTitle      = "🌯 <b>%s</b>"
	placeCardWhere      = "📍 %s"
	ratingLine          = "★ <b>%s</b> · %d %s"
	fallbackDateLayout  = "02.01.2006"
	dishLine            = "• %s"
	dishCardTitle       = "🍽 <b>%s</b>"
	dishCardPlace       = "🌯 %s"
	reviewLine          = "💬 <b>%s</b>%s ★%s%s"
	reviewTextPart      = " — %s"
	reviewPhotoTag      = " 📷"
	osmAttribution      = "\n<i>© <a href=\"https://www.openstreetmap.org/copyright\">OpenStreetMap contributors</a>, ODbL</i>"
	invalidText         = "⚠️ %s"
	btnPlacePrefix      = "🌯 "
	btnDishPrefix       = "🍽 "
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
	osmUncertainIcon    = "📋 "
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
	comparePlaceLine    = "%d. 🌯 <b>%s</b> (%s) — ★%s"
	compareChoiceBtnFmt = "🌯 %s (★%s)"
	compareWinnerLine   = "🏆 <b>%s</b> (%s) — ★<b>%s</b>"
	compareLoserLine    = "🌯 <b>%s</b> (%s) — ★<b>%s</b>"
	btnScoreMinusFmt    = "−0.1 (★%s)"
	btnScorePlusFmt     = "+0.1 (★%s)"
	btnRateStarFmt      = "⭐%d"
)

const googleMapsDirectionsURL = "https://www.google.com/maps/dir/?api=1&destination="

var badgeIcons = [domain.BadgeCount]string{"🧭", "📸", "✍️", "🍽", "🗺", "📍"}

type texts struct {
	btnUseCity              string
	preferredCitySavedText  string
	cmdPrivacyDesc          string
	publishPlaceText        string
	btnChangeCity           string
	btnSkipAddress          string
	btnShareLocation        string
	btnRefreshLocation      string
	btnPublishPlace         string
	pickPlaceCityText       string
	noPlaceCitiesText       string
	noPlaceCityMatchesText  string
	placeLocationStepText   string
	placeDraftExpiredText   string
	nearbyExpiredText       string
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
	btnRetryNearby          string
	btnCities               string
	btnChooseCity           string
	chooseCityText          string
	nearbyLoadingText       string
	btnAdd                  string
	btnLang                 string
	btnProfile              string
	btnTopAuthors           string
	btnRateLater            string
	btnCancelReminder       string
	reminderSetText         string
	reminderSetMorningText  string
	reminderCancelledText   string
	reminderText            string
	topAuthorsTitle         string
	topAuthorsEmpty         string
	topAuthorsHint          string
	btnDeleteRating         string
	btnConfirmDeleteRating  string
	askDeleteRatingText     string
	ratingDeletedText       string
	btnRate                 string
	btnAddDish              string
	btnChangeRating         string
	btnUpdatePrice          string
	btnSetPrice             string
	btnAllDishesFmt         string
	btnSavePlace            string
	btnSavedPlace           string
	btnMyRatings            string
	btnOpenSaved            string
	btnPublicNameOn         string
	btnPublicNameOff        string
	btnBackProfile          string
	btnMap                  string
	btnPlacesMap            string
	btnWalk                 string
	btnMore                 string
	btnGoogleReviews        string
	btnYandexReviews        string
	btnYandexReviewsEdit    string
	askYandexReviewsText    string
	phYandexReviews         string
	yandexUpdatedText       string
	btnBack                 string
	btnBackCityTop          string
	btnBackCard             string
	btnBackDishCard         string
	btnCancel               string
	btnAllCities            string
	btnShowList             string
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
	btnAddReview            string
	btnPhoto                string
	btnHide                 string
	btnModeration           string
	btnConfirmHide          string
	btnHideReview           string
	btnMerge                string
	btnModOpenPlace         string
	btnModOpenDish          string
	btnModUnhidePlace       string
	btnDupMatchPrefix       string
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
	rateLimitText           string
	contributionLimitText   string
	askMergeTargetText      string
	mergeNoTargetsText      string
	rateSavedText           string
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
	rankNames               [4]string
	nextRankFmt             string
	badgeNames              [domain.BadgeCount]string
	profileBadgesEmpty      string
	badgeUnlockedOneFmt     string
	badgeUnlockedManyFmt    string
	btnComparePlaces        string
	compareEmptyText        string
	compareStaleText        string
	compareTitle            string
	btnCompareTieNext       string
	compareSavedTitle       string
	btnCompareNext          string
	btnCompareWithMine      string
	rateCompareAskText      string
	btnCompareBetter        string
	btnCompareSameFmt       string
	btnCompareWorse         string
	btnBackNormalRate       string
	rateCompareResultText   string
	btnSaveComparedScoreFmt string
	pubNameOn               string
	pubNameOff              string
	toastPubNameOn          string
	toastPubNameOff         string
	myRatingsTitle          string
	myRatingsEmpty          string
	askReportPlaceText      string
	askReportDishText       string
	reportSavedText         string
	askHidePlaceText        string
	askHideDishText         string
	placeHiddenText         string
	placeUnhiddenText       string
	dishHiddenText          string
	reviewHiddenText        string
	placeMergedText         string
	modReportPlaceText      string
	modReportDishText       string
	modNewPlaceText         string
	modPhotoPlaceText       string
	modPhotoDishText        string
	unsupportedText         string
	notFoundText            string
	internalErrorText       string
	errScoreRange           string
	errPriceFormat          string
	errNameEmpty            string
	errNameTooLong          string
	errAddressTooLong       string
	errQueryTooLong         string
	errDuplicateDish        string
	errReviewEmpty          string
	errReviewTooLong        string
	errInvalidPhoto         string
	errMergeSamePlace       string
	errInvalidReport        string
	errYandexReviewsURL     string
	invalidInputText        string
	nearbyTitle             string
	nearbyExtTitle          string
	nearbyMapSummaryFmt     string
	nearbyUnratedHint       string
	nearbyEmpty             string
	citiesTitle             string
	citiesEmpty             string
	cityTitle               string
	cityMapSummaryFmt       string
	cityEmpty               string
	cityNoPlaces            string
	noRatings               string
	fewRatings              string
	placeLineUnrated        string
	osmShawarmaUncertain    string
	osmFirstRatingFmt       string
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
	wDragHint               string
	wNearbyHdr              string
	wNearbyShortHdr         string
	wNearbyExtHdr           string
	wNearbyExtShortHdr      string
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
		btnUseCity:             "Выбрать город для поиска",
		preferredCitySavedText: "Город для поиска и добавления — <b>%s</b>.",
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
			"• /lang — сменить язык (RU / EN / GE)\n" +
			"• /privacy — политика данных и удаление аккаунта\n" +
			"• /cancel — отменить текущий шаг\n\n" +
			"Оценки ставятся от 1.0 до 5.0 с шагом 0.1, к оценке можно добавить короткий отзыв и фото.",
		privacyText: "🔒 <b>Политика данных Шавометра</b>\n\n" +
			"Картографическая подложка Mini App загружается с OpenFreeMap. По запросам фрагментов карты можно определить видимую область. Кнопка «Показать меня» по согласию использует геопозицию на устройстве. Бот не передаёт точные координаты пользователя сервису карты. Кнопка «Пешком» передаёт навигатору только точку заведения. Старт маршрута навигатор запрашивает сам.\n\n" +
			"В карточке из OpenStreetMap видна дата самой ранней из оставшихся оценок заведения. Эта дата показывается отдельно от имени автора.\n\n" +
			"Точка для «Рядом» используется на сервере бота и хранится в памяти до 10 минут для повторного поиска и просмотра результатов. /cancel очищает её сразу. Выбранный город сохраняется для следующих поисков и добавлений. Адрес и точка заведения появляются в каталоге после подтверждения.\n\nКнопка «🗑 Удалить оценку» в карточке удаляет твою оценку с отзывом и фото. /delete_me удаляет данные из рабочей базы. В базе также хранятся данные профиля Telegram, разовые напоминания об оценке (до отправки, отмены или оценки заведения), оценки, отзывы и жалобы. Имя в отзывах, у первооткрывателя и в авторах города показывается, только если включить это в профиле; тогда рядом с именем отображаются полученные в боте значки достижений, а в авторах города — число оценок. Технические логи с ID удаляются при ротации. Для суточного лимита бот записывает Telegram ID и время новых оценок, правок цен и добавления или замены фото в отзывах. Запись о времени удалённой оценки учитывается в лимите 24 часа с момента оценки. Дни активности, события и жалобы удаляются через 30 дней. Чтобы поздравление с бейджем не повторялось, бот хранит отметку об уведомлении до удаления аккаунта. Опубликованные карточки остаются в каталоге без связи с профилем.\n\nОператор — Константин Александрович Тарасов, k.a.tarasov@yandex.ru. Данные хранятся на сервере Google Cloud, диск и его снимки шифруются, снимки хранятся до 7 дней. По этому адресу можно запросить копию данных, исправление или отзыв согласия, ответ придёт за 30 дней.",
		askDeleteMeText:    "🗑 Удалить твой профиль, выбранный город, оценки, отзывы и привязки к фото?\nЭто действие нельзя отменить.",
		cmdPrivacyDesc:     "Политика данных и удаление аккаунта",
		deletedMeText:      "✅ Твои данные, оценки и отзывы удалены.",
		btnDeleteMe:        "🗑 Удалить мои данные",
		btnConfirmDeleteMe: "🗑 Да, удалить навсегда",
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
		btnRetryNearby:         "📍 Повторить поиск",
		btnCities:              "🏙 Города",
		btnChooseCity:          "🏙 Выбрать город",
		chooseCityText:         "Выбери город из списка ниже.",
		nearbyLoadingText:      "Ищу заведения рядом…",
		btnAdd:                 "➕ Добавить заведение",
		btnLang:                "🌐 Язык",
		btnProfile:             "👤 Профиль",
		btnTopAuthors:          "🏅 Авторы города",
		btnRateLater:           "🔔 Оценить позже",
		btnCancelReminder:      "🔕 Не напоминать",
		reminderSetText:        "🔔 Напомню оценить «%s» через 2 часа. Пришлю одно сообщение.",
		reminderSetMorningText: "🔔 Напомню оценить «%s» утром, чтобы не писать ночью. Пришлю одно сообщение.",
		reminderCancelledText:  "🔕 Напоминание отменено",
		reminderText:           "🌯 Как тебе «%s»? Поставь оценку, пока впечатление свежее.",
		topAuthorsTitle:        "🏅 <b>Авторы города %s</b>",
		topAuthorsEmpty:        "Пока здесь никого нет.",
		topAuthorsHint:         "В список попадают те, кто включил показ имени в профиле. Число — оценки заведений и блюд в этом городе.",
		btnDeleteRating:        "🗑 Удалить оценку",
		btnConfirmDeleteRating: "🗑 Да, удалить",
		askDeleteRatingText:    "🗑 Удалить твою оценку «%s» вместе с отзывом и фото?",
		ratingDeletedText:      "🗑 Оценка удалена",
		btnRate:                "⭐ Оценить",
		btnAddDish:             "Добавить блюдо",
		btnChangeRating:        "✏️ Изменить оценку",
		btnUpdatePrice:         "💰 Обновить цену",
		btnSetPrice:            "💰 Указать цену",
		btnAllDishesFmt:        "🍽 Все блюда (%d)",
		btnSavePlace:           "Сохранить",
		btnSavedPlace:          "✓ Сохранено",
		btnMyRatings:           "Мои оценки",
		btnOpenSaved:           "Сохранённые",
		btnPublicNameOn:        "🧭 Показывать моё имя",
		btnPublicNameOff:       "🙈 Скрыть моё имя",
		btnBackProfile:         "← В профиль",
		btnMap:                 "🗺 На карте",
		btnPlacesMap:           "🗺 Карта мест",
		btnWalk:                "🚶 Пешком",
		btnMore:                "⋯ Ещё",
		btnGoogleReviews:       "⭐ Google Maps",
		btnYandexReviews:       "⭐ Яндекс Карты",
		btnYandexReviewsEdit:   "Ссылка на отзывы Яндекса",
		askYandexReviewsText:   "Пришли ссылку на вкладку «Отзывы» нужного филиала в Яндекс Картах — полный адрес вида <code>https://yandex.ru/maps/org/.../.../reviews/</code>.\n\nЧтобы убрать ссылку, пришли <code>-</code>.",
		phYandexReviews:        "https://yandex.ru/maps/org/…/reviews/",
		yandexUpdatedText:      "Ссылка на отзывы Яндекс Карт обновлена.",
		btnBack:                "← К заведению",
		btnBackCityTop:         "← К топу города",
		btnBackCard:            "← К карточке",
		btnBackDishCard:        "← К блюду",
		btnCancel:              "✖️ Отмена",
		btnAllCities:           "Все города",
		btnShowList:            "Показать списком",
		btnShare:               "Поделиться",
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
		btnAddReview:           "💬 Добавить отзыв или фото",
		btnPhoto:               "📷 Фото",
		btnHide:                "🙈 Скрыть",
		btnModeration:          "Модерация",
		btnConfirmHide:         "🙈 Да, скрыть",
		btnHideReview:          "🧹 Скрыть отзыв",
		btnMerge:               "🔀 Объединить",
		btnModOpenPlace:        "🌯 Открыть заведение",
		btnModOpenDish:         "🍽 Открыть блюдо",
		btnModUnhidePlace:      "↩️ Вернуть заведение",
		btnDupMatchPrefix:      "✅ Да, это %s",
		duplicatePlacesText:    "🤔 Похожее место рядом уже может быть в каталоге для «%s».\nЭто одно из них?",
		dupOpenedText:          "Открываю карточку заведения",
		duplicateDishText:      "⚠️ Блюдо «%s» уже есть в этом заведении.\nОткрой его, чтобы поставить оценку, или напиши другое название.",
		dupDishOpenedText:      "Открываю карточку блюда",

		askLangText:   "🌐 Выбери язык интерфейса:",
		langSavedText: "✅ Язык изменён на русский",

		askPlaceNameText:       "📍 %s\n\nКак называется заведение?",
		askDishNameText:        "Какое блюдо добавить в «%s»? Например: <i>Шаурма классическая</i>",
		askDishPriceText:       "Сколько стоит «%s»? Напиши число, например <i>12.50</i>\nНе знаешь — отправь «-»",
		askUpdateDishPriceText: "Какая сейчас цена у «%s»? Напиши число, например <i>12.50</i>",
		askRateText:            "Оцени «%s» от 1 до 5",
		askReviewText:          "💬 Напиши короткий отзыв (до 300 символов) или пришли фото шаурмы",
		rateLimitText:          "⏳ Достигнут лимит оценок за 24 часа. Попробуй позже",
		contributionLimitText:  "⏳ Достигнут лимит добавлений, правок и жалоб за 24 часа. Попробуй позже",
		askMergeTargetText:     "🔀 С каким заведением объединить «%s»?\nОценки и блюда перенесутся, а дубль скроется",
		mergeNoTargetsText:     "В этом городе пока нет других заведений для объединения",
		rateSavedText:          "✅ Оценка %s сохранена",
		myScoreLine:            "⭐ Твоя оценка: <b>%s</b>",
		reviewSavedText:        "✅ Отзыв сохранён",
		placeSavedText:         "✅ Заведение добавлено. Поставь первую оценку!",
		dishSavedText:          "✅ Блюдо добавлено",
		dishPriceUpdatedText:   "✅ Цена блюда обновлена",
		priceUpdatedLine:       "💰 Цена обновлена <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:        "🔖 Добавлено в «Хочу попробовать»",
		toastPlaceUnsaved:      "Убрано из сохранённых",
		savedPlacesTitle:       "🔖 <b>Хочу попробовать</b>",
		savedPlacesEmpty:       "🔖 Список «Хочу попробовать» пока пуст.\nОткрой карточку заведения и нажми «Сохранить».",
		pioneerLine:            "🧭 Первооткрыватель: <b>%s</b>%s",
		profileText: "👤 <b>Твой профиль в Шавометре</b>\n\n" +
			"🎖 Звание: <b>%s</b>%s\n" +
			"🏅 Бейджи: %s\n" +
			"⭐ Поставлено оценок: <b>%d</b>\n" +
			"➕ Добавлено заведений: <b>%d</b>\n" +
			"🧭 Открыто мест первым: <b>%d</b>\n" +
			"🔖 Хочу попробовать: <b>%d</b>\n\n" +
			"Показ твоего имени и бейджей в отзывах, у первооткрывателя и в авторах города: <b>%s</b>",
		rankNames:               [4]string{"Новичок", "Дегустатор", "Знаток", "Гуру шаурмы"},
		nextRankFmt:             " · дальше «%s» с %d оценок",
		badgeNames:              [domain.BadgeCount]string{"Первооткрыватель", "Фотоохотник", "Автор отзывов", "Знаток меню", "Путешественник", "Картограф"},
		profileBadgesEmpty:      "пока нет — оцени место первым или добавь фото к отзыву",
		badgeUnlockedOneFmt:     "🎉 <b>Новый бейдж:</b> %s",
		badgeUnlockedManyFmt:    "🎉 <b>Новые бейджи:</b> %s",
		btnComparePlaces:        "⚖️ Сравнить места",
		compareEmptyText:        "⚖️ Для дуэли нужны два заведения с разницей в оценках не больше 0,1.",
		compareStaleText:        "Эта пара устарела. Открой сравнение заново.",
		compareTitle:            "⚖️ <b>Где шаурма вкуснее?</b>\nВыбери фаворита — твои оценки уточнятся на 0.1:",
		btnCompareTieNext:       "🤝 Ничья / Другая пара",
		compareSavedTitle:       "✅ <b>Оценки уточнены</b>",
		btnCompareNext:          "🔄 Следующая пара",
		btnCompareWithMine:      "⚖️ Сравнить с моими",
		rateCompareAskText:      "⚖️ Как «<b>%s</b>» по сравнению с «<b>%s</b>» (%s, твоя ★<b>%s</b>)?",
		btnCompareBetter:        "😋 Вкуснее",
		btnCompareSameFmt:       "🤝 Так же (★%s)",
		btnCompareWorse:         "😕 Слабее",
		btnBackNormalRate:       "← К обычной оценке",
		rateCompareResultText:   "⚖️ Для «<b>%s</b>» по сравнению с твоими местами подходит оценка ★<b>%s</b>.\nСохранить или подправить на 0.1?",
		btnSaveComparedScoreFmt: "✅ Поставить ★%s",
		pubNameOn:               "включено",
		pubNameOff:              "выключено",
		toastPubNameOn:          "🧭 Показ имени включён",
		toastPubNameOff:         "🙈 Показ имени выключен",
		myRatingsTitle:          "📋 <b>Твои оценки</b>",
		myRatingsEmpty:          "📋 У тебя пока нет оценок.\nОткрой заведение рядом или в городе и поставь первую оценку!",
		askReportPlaceText:      "🚩 <b>Что не так с «%s»?</b>",
		askReportDishText:       "🚩 <b>Что не так с блюдом «%s»?</b>",
		reportSavedText:         "🚩 Жалоба отправлена модераторам",
		askHidePlaceText:        "🙈 Скрыть заведение «%s» из каталога?",
		askHideDishText:         "🙈 Скрыть блюдо «%s» из карточки заведения?",
		placeHiddenText:         "🙈 Заведение скрыто",
		placeUnhiddenText:       "↩️ Заведение возвращено в каталог",
		dishHiddenText:          "🙈 Блюдо скрыто",
		reviewHiddenText:        "🧹 Отзыв скрыт",
		placeMergedText:         "🔀 Заведения объединены",
		modReportPlaceText:      "🚩 Жалоба на заведение «%s» (%s) — %s",
		modReportDishText:       "🚩 Жалоба на блюдо «%s» (%s) — %s",
		modNewPlaceText:         "🆕 Новое заведение «%s» (%s)",
		modPhotoPlaceText:       "📷 Новое фото в отзыве к «%s» (%s)",
		modPhotoDishText:        "📷 Новое фото к блюду «%s» (%s)",
		unsupportedText:         "Эта страна пока не поддерживается 🙏 Мы уже знаем о ней",
		notFoundText:            "Не нашёл — возможно, запись скрыли",
		internalErrorText:       "Что-то пошло не так, попробуй ещё раз",
		errScoreRange:           "оценка должна быть числом от 1 до 5",
		errPriceFormat:          "цена должна быть числом, например 14 или 12.50",
		errNameEmpty:            "напиши название",
		errNameTooLong:          "название длиннее 100 символов",
		errAddressTooLong:       "адрес длиннее 200 символов",
		errQueryTooLong:         "запрос длиннее 100 символов",
		errDuplicateDish:        "такое блюдо уже есть в этом заведении",
		errReviewEmpty:          "напиши отзыв или отправь фото",
		errReviewTooLong:        "отзыв длиннее 300 символов",
		errInvalidPhoto:         "не удалось принять это фото",
		errMergeSamePlace:       "выбери другое заведение для объединения",
		errInvalidReport:        "выбери причину жалобы кнопкой",
		errYandexReviewsURL:     "нужна ссылка на вкладку «Отзывы» филиала вида https://yandex.ru/maps/org/.../.../reviews/ или «-», чтобы убрать",
		invalidInputText:        "проверь введённые данные",

		nearbyTitle:            "📍 <b>Рядом с тобой</b>",
		nearbyExtTitle:         "📍 <b>В 3 км пусто — ближайшие в 10 км</b>",
		nearbyMapSummaryFmt:    "%s\n\nНайдено %d %s — открой карту или разверни список в чате.",
		nearbyUnratedHint:      "\n\n💡 Рядом %d %s без оценок. Поставь первую оценку!",
		nearbyEmpty:            "📍 Рядом не нашлось заведений. Посмотри места в городе или добавь своё.",
		citiesTitle:            "🏙 <b>Города</b>\n\nНа кнопке — число заведений и средняя оценка",
		citiesEmpty:            "🏙 Пока ни одного города.\nОтправь геопозицию или добавь первое заведение!",
		cityTitle:              "🏆 <b>%s</b>",
		cityMapSummaryFmt:      "🏆 <b>%s</b>\n\nВ каталоге %d %s — открой карту или разверни список в чате.",
		cityEmpty:              "🏙 <b>%s</b>: пока нет заведений.\nДобавь первое!",
		cityNoPlaces:           "пока нет заведений",
		noRatings:              "пока без оценок",
		fewRatings:             "мало оценок",
		placeLineUnrated:       "%d. %s — пока без оценок",
		osmShawarmaUncertain:   "Нет данных о шаурме в меню",
		osmFirstRatingFmt:      "Первая оценка: %s",
		unratedLine:            "☆ пока без оценок",
		lastRatedSuffix:        " · последняя <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:            "\n<b>Блюда:</b>",
		placeDishesTitle:       "🍽 <b>Блюда в «%s»</b>",
		dishesEmpty:            "\nБлюд пока нет — добавь первое",
		reviewsTitle:           "\n<b>Отзывы:</b>",
		anonymousAuthor:        "Гость",
		metersText:             "%d м",
		kilometersText:         "%d.%d км",
		wPresetGreat:           "😍 Отлично",
		wPresetOkay:            "🙂 Нормально",
		wPresetMeh:             "😕 Так себе",
		wBtnRate:               "⭐ Оценить",
		wBtnChange:             "✏️ Изменить",
		wSaving:                "Сохраняю…",
		wSavedPrefix:           "Твоя оценка",
		wDragHint:              "Потяни ползунок →",
		wNearbyHdr:             "📍 Рядом с тобой",
		wNearbyShortHdr:        "📍 Рядом",
		wNearbyExtHdr:          "📍 Ближайшие в 10 км",
		wNearbyExtShortHdr:     "📍 В 10 км",
		wTabPlaces:             "🌯 Заведения",
		wTabDishes:             "🍽 Блюда",
		wSortNear:              "По расстоянию ↕",
		wSortRating:            "По рейтингу ↕",
		wSortReviews:           "По числу оценок ↕",
		wListEmpty:             "Пока пусто",
		wLoading:               "Загрузка…",
		wOpening:               "Открываю…",
		wWaitHint:              "Подожди пару секунд…",
		ratingWords:            [3]string{"оценка", "оценки", "оценок"},
		placeWords:             [3]string{"место", "места", "мест"},
		btnChangeCity:          "Сменить город",
		btnSkipAddress:         "Без адреса",
		btnShareLocation:       "📍 Отправить геопозицию",
		btnRefreshLocation:     "📍 Обновить геопозицию",
		btnPublishPlace:        "Опубликовать заведение",
		pickPlaceCityText:      "Выбери город заведения или введи его название. Бот запомнит выбор.",
		noPlaceCitiesText:      "В каталоге пока нет городов.",
		noPlaceCityMatchesText: "Город не найден. Попробуй другое название.",
		placeLocationStepText:  "Чтобы добавить точку, сначала выбери город и открой шаг с адресом.",
		placeDraftExpiredText:  "Черновик истёк. Начни добавление заново.",
		nearbyExpiredText:      "Поиск истёк. Начни новый поиск и отправь геопозицию ещё раз.",
		askPlaceWhereText:      "📍 <b>%s</b>\nУкажи публичный адрес заведения или выбери его точку через 📎 → Геопозиция. Можно продолжить без адреса.",
		publishPlaceText:       "Опубликовать «%s» в городе <b>%s</b>? Адрес и точка заведения будут видны всем.",
		askNearbyText:          "Нажми внизу <b>«📍 Отправить геопозицию»</b>.\n\nБот найдёт заведения рядом. Для повторного поиска точка хранится в памяти сервера до 10 минут.\n\nБез геопозиции можно выбрать город.",
	},
	domain.LangEN: {
		btnUseCity:             "Set as search city",
		preferredCitySavedText: "Your city for search and new places is <b>%s</b>.",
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
			"• /lang — switch language (RU / EN / GE)\n" +
			"• /privacy — privacy policy and data deletion\n" +
			"• /cancel — cancel the current step\n\n" +
			"Rate places and dishes from 1.0 to 5.0 (step 0.1) and attach a short review or photo.",
		privacyText: "🔒 <b>Shavometr Privacy Policy</b>\n\n" +
			"The Mini App loads its basemap from OpenFreeMap. Tile requests can reveal the area on screen. With permission, “Show my location” uses your location on your device. The bot does not send your precise coordinates to the map provider. “Walking directions” sends only the venue location to the navigation service, which requests the starting point separately.\n\n" +
			"An OpenStreetMap place card shows the date of the earliest remaining rating of the place. The date is shown separately from the author’s name.\n\n" +
			"Nearby uses your location on the bot server and keeps it in memory for up to 10 minutes so you can search again and browse results. /cancel clears it immediately. Your chosen city is saved for future searches and submissions. A place’s address and pin appear in the catalog after confirmation.\n\nThe \"🗑 Delete rating\" button on a card deletes your rating with its review and photo. /delete_me removes your data from the live database. The database also stores Telegram profile data, one-off rating reminders (until sent, cancelled, or you rate the place), ratings, reviews and reports. Your name in reviews, pioneer badges and city authors is shown only if you turn it on in your profile; when enabled, achievement badges earned in the bot appear next to your name, and city authors also shows your rating count. Technical logs with your ID are cleared on rotation. For the daily limit, the bot records the Telegram ID and time of new ratings, price edits, and review photo additions or replacements. A deleted rating still counts toward the limit for 24 hours from when you rated. Active dates, events and reports are deleted after 30 days. The bot keeps a record of badge notifications until you delete your account to prevent repeat messages. Published cards stay in the catalog without a link to your profile.\n\nController: Konstantin Aleksandrovich Tarasov, k.a.tarasov@yandex.ru. Data is stored on a Google Cloud server; the disk and its snapshots are encrypted, and snapshots are kept for up to 7 days. Write to this address to ask for a copy of your data, correction or withdrawal of consent; you will get a reply within 30 days.",
		askDeleteMeText:    "🗑 Delete your profile, chosen city, ratings, reviews and photo references?\nThis cannot be undone.",
		cmdPrivacyDesc:     "Privacy policy and account deletion",
		deletedMeText:      "✅ Your data, ratings, and reviews have been deleted.",
		btnDeleteMe:        "🗑 Delete my data",
		btnConfirmDeleteMe: "🗑 Yes, delete permanently",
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
		btnRetryNearby:         "📍 Search again",
		btnCities:              "🏙 Cities",
		btnChooseCity:          "🏙 Choose city",
		chooseCityText:         "Choose a city from the list below.",
		nearbyLoadingText:      "Looking for places nearby…",
		btnAdd:                 "➕ Add place",
		btnLang:                "🌐 Language",
		btnProfile:             "👤 Profile",
		btnTopAuthors:          "🏅 City authors",
		btnRateLater:           "🔔 Rate later",
		btnCancelReminder:      "🔕 Don't remind me",
		reminderSetText:        "🔔 I'll remind you to rate \"%s\" in 2 hours. Just one message.",
		reminderSetMorningText: "🔔 I'll remind you to rate \"%s\" in the morning, not at night. Just one message.",
		reminderCancelledText:  "🔕 Reminder cancelled",
		reminderText:           "🌯 How was \"%s\"? Rate it while the impression is fresh.",
		topAuthorsTitle:        "🏅 <b>Top authors in %s</b>",
		topAuthorsEmpty:        "No one here yet.",
		topAuthorsHint:         "Only people who turned on name display in their profile are listed. The number counts their place and dish ratings in this city.",
		btnDeleteRating:        "🗑 Delete rating",
		btnConfirmDeleteRating: "🗑 Yes, delete",
		askDeleteRatingText:    "🗑 Delete your rating for \"%s\" along with its review and photo?",
		ratingDeletedText:      "🗑 Rating deleted",
		btnRate:                "⭐ Rate",
		btnAddDish:             "Add dish",
		btnChangeRating:        "✏️ Change rating",
		btnUpdatePrice:         "💰 Update price",
		btnSetPrice:            "💰 Add price",
		btnAllDishesFmt:        "🍽 All dishes (%d)",
		btnSavePlace:           "Save",
		btnSavedPlace:          "✓ Saved",
		btnMyRatings:           "My ratings",
		btnOpenSaved:           "Saved",
		btnPublicNameOn:        "🧭 Show my name",
		btnPublicNameOff:       "🙈 Hide my name",
		btnBackProfile:         "← Back to profile",
		btnMap:                 "🗺 On map",
		btnPlacesMap:           "🗺 Map of places",
		btnWalk:                "🚶 Walking directions",
		btnMore:                "⋯ More",
		btnGoogleReviews:       "⭐ Google Maps",
		btnYandexReviews:       "⭐ Yandex Maps",
		btnYandexReviewsEdit:   "Yandex reviews link",
		askYandexReviewsText:   "Send the link to the Reviews tab of this exact branch in Yandex Maps — a full address like <code>https://yandex.ru/maps/org/.../.../reviews/</code>.\n\nTo remove the link, send <code>-</code>.",
		phYandexReviews:        "https://yandex.ru/maps/org/…/reviews/",
		yandexUpdatedText:      "Yandex Maps reviews link updated.",
		btnBack:                "← Back to place",
		btnBackCityTop:         "← Back to city ranking",
		btnBackCard:            "← To card",
		btnBackDishCard:        "← To dish",
		btnCancel:              "✖️ Cancel",
		btnAllCities:           "All cities",
		btnShowList:            "Show as list",
		btnShare:               "Share",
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
		btnAddReview:           "💬 Add a review or photo",
		btnPhoto:               "📷 Photo",
		btnHide:                "🙈 Hide",
		btnModeration:          "Moderation",
		btnConfirmHide:         "🙈 Yes, hide",
		btnHideReview:          "🧹 Hide review",
		btnMerge:               "🔀 Merge",
		btnModOpenPlace:        "🌯 Open place",
		btnModOpenDish:         "🍽 Open dish",
		btnModUnhidePlace:      "↩️ Restore place",
		btnDupMatchPrefix:      "✅ Yes, %s",
		duplicatePlacesText:    "🤔 A similar spot nearby may already exist for \"%s\".\nIs it one of these?",
		dupOpenedText:          "Opening place card",
		duplicateDishText:      "⚠️ \"%s\" already exists at this place.\nOpen it to leave a rating, or type another dish name.",
		dupDishOpenedText:      "Opening dish card",

		askLangText:   "🌐 Choose your language:",
		langSavedText: "✅ Language switched to English",

		askPlaceNameText:       "📍 %s\n\nWhat is the name of the place?",
		askDishNameText:        "Which dish to add to \"%s\"? For example: <i>Classic shawarma</i>",
		askDishPriceText:       "How much does \"%s\" cost? Enter a number, e.g. <i>12.50</i>\nIf unknown, send \"-\"",
		askUpdateDishPriceText: "What is the current price of \"%s\"? Enter a number, e.g. <i>12.50</i>",
		askRateText:            "Rate \"%s\" from 1 to 5",
		askReviewText:          "💬 Write a short review (up to 300 characters) or send a photo of the shawarma",
		rateLimitText:          "⏳ 24-hour rating limit reached. Please try again later",
		contributionLimitText:  "⏳ 24-hour limit for additions, edits and reports reached. Please try again later",
		askMergeTargetText:     "🔀 Merge \"%s\" into which place?\nRatings and dishes will be moved and the duplicate hidden",
		mergeNoTargetsText:     "No other places in this city to merge with",
		rateSavedText:          "✅ Rating %s saved",
		myScoreLine:            "⭐ Your rating: <b>%s</b>",
		reviewSavedText:        "✅ Review saved",
		placeSavedText:         "✅ Place added. Leave the first rating!",
		dishSavedText:          "✅ Dish added",
		dishPriceUpdatedText:   "✅ Dish price updated",
		priceUpdatedLine:       "💰 Price updated <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:        "🔖 Added to Want to try",
		toastPlaceUnsaved:      "Removed from Want to try",
		savedPlacesTitle:       "🔖 <b>Want to try</b>",
		savedPlacesEmpty:       "🔖 Your \"Want to try\" list is empty.\nOpen any place card and tap \"Save\".",
		pioneerLine:            "🧭 Pioneer: <b>%s</b>%s",
		profileText: "👤 <b>Your Shavometr Profile</b>\n\n" +
			"🎖 Rank: <b>%s</b>%s\n" +
			"🏅 Badges: %s\n" +
			"⭐ Ratings given: <b>%d</b>\n" +
			"➕ Places added: <b>%d</b>\n" +
			"🧭 Pioneered places: <b>%d</b>\n" +
			"🔖 Want to try: <b>%d</b>\n\n" +
			"Show your name and badges in reviews, as a pioneer and in city authors: <b>%s</b>",
		rankNames:               [4]string{"Newcomer", "Taster", "Connoisseur", "Shawarma guru"},
		nextRankFmt:             " · next: %s at %d ratings",
		badgeNames:              [domain.BadgeCount]string{"Pioneer", "Photo hunter", "Reviewer", "Menu critic", "Traveler", "Mapper"},
		profileBadgesEmpty:      "none yet — rate an unrated place first or attach a photo to a review",
		badgeUnlockedOneFmt:     "🎉 <b>New badge:</b> %s",
		badgeUnlockedManyFmt:    "🎉 <b>New badges:</b> %s",
		btnComparePlaces:        "⚖️ Compare places",
		compareEmptyText:        "⚖️ To compare two places, their ratings must be within 0.1 of each other.",
		compareStaleText:        "This comparison has expired. Open a new pair.",
		compareTitle:            "⚖️ <b>Where is the shawarma better?</b>\nPick your favorite to fine-tune your ratings by 0.1:",
		btnCompareTieNext:       "🤝 Tie / Another pair",
		compareSavedTitle:       "✅ <b>Ratings updated</b>",
		btnCompareNext:          "🔄 Next pair",
		btnCompareWithMine:      "⚖️ Compare with mine",
		rateCompareAskText:      "⚖️ How does “<b>%s</b>” compare to “<b>%s</b>” (%s, your ★<b>%s</b>)?",
		btnCompareBetter:        "😋 Better",
		btnCompareSameFmt:       "🤝 Same (★%s)",
		btnCompareWorse:         "😕 Worse",
		btnBackNormalRate:       "← Regular rating",
		rateCompareResultText:   "⚖️ For “<b>%s</b>”, based on your places, the suggested score is ★<b>%s</b>.\nSave it or adjust by 0.1?",
		btnSaveComparedScoreFmt: "✅ Save ★%s",
		pubNameOn:               "on",
		pubNameOff:              "off",
		toastPubNameOn:          "🧭 Name display on",
		toastPubNameOff:         "🙈 Name display off",
		myRatingsTitle:          "📋 <b>Your ratings</b>",
		myRatingsEmpty:          "📋 You haven't rated anything yet.\nOpen a spot nearby or in your city to leave your first score!",
		askReportPlaceText:      "🚩 <b>What's wrong with \"%s\"?</b>",
		askReportDishText:       "🚩 <b>What's wrong with dish \"%s\"?</b>",
		reportSavedText:         "🚩 Report sent to moderators",
		askHidePlaceText:        "🙈 Hide place \"%s\" from the catalog?",
		askHideDishText:         "🙈 Hide dish \"%s\" from this place?",
		placeHiddenText:         "🙈 Place hidden",
		placeUnhiddenText:       "↩️ Place restored to catalog",
		dishHiddenText:          "🙈 Dish hidden",
		reviewHiddenText:        "🧹 Review hidden",
		placeMergedText:         "🔀 Places merged",
		modReportPlaceText:      "🚩 Report on place \"%s\" (%s) — %s",
		modReportDishText:       "🚩 Report on dish \"%s\" (%s) — %s",
		modNewPlaceText:         "🆕 New place \"%s\" (%s)",
		modPhotoPlaceText:       "📷 New review photo on \"%s\" (%s)",
		modPhotoDishText:        "📷 New review photo on dish \"%s\" (%s)",
		unsupportedText:         "This country is not supported yet 🙏 We're already aware of it",
		notFoundText:            "Not found — it may have been hidden",
		internalErrorText:       "Something went wrong, please try again",
		errScoreRange:           "Score must be a number from 1 to 5",
		errPriceFormat:          "Price must be a number, e.g. 14 or 12.50",
		errNameEmpty:            "Please enter a name",
		errNameTooLong:          "Name must be up to 100 characters",
		errAddressTooLong:       "Address must be up to 200 characters",
		errQueryTooLong:         "Search query must be up to 100 characters",
		errDuplicateDish:        "This dish already exists at this place",
		errReviewEmpty:          "Write a review or send a photo",
		errReviewTooLong:        "Review must be up to 300 characters",
		errInvalidPhoto:         "Invalid photo",
		errMergeSamePlace:       "Choose a different place to merge with",
		errInvalidReport:        "Please select a report reason",
		errYandexReviewsURL:     "send a link to a branch's Reviews tab like https://yandex.ru/maps/org/.../.../reviews/ or \"-\" to remove it",
		invalidInputText:        "Please check your input",

		nearbyTitle:            "📍 <b>Near you</b>",
		nearbyExtTitle:         "📍 <b>Nothing within 3 km — nearest within 10 km</b>",
		nearbyMapSummaryFmt:    "%s\n\nFound %d %s — open the map or show the list in chat.",
		nearbyUnratedHint:      "\n\n💡 %d %s nearby without ratings. Leave the first rating!",
		nearbyEmpty:            "📍 No places found nearby. Browse places by city or add one.",
		citiesTitle:            "🏙 <b>Cities</b>\n\nEach button shows places count and average score",
		citiesEmpty:            "🏙 No cities yet.\nShare your location or add the first place!",
		cityTitle:              "🏆 <b>%s</b>",
		cityMapSummaryFmt:      "🏆 <b>%s</b>\n\n%d %s in the catalog — open the map or show the list in chat.",
		cityEmpty:              "🏙 <b>%s</b>: no places yet.\nBe the first!",
		cityNoPlaces:           "no places yet",
		noRatings:              "no ratings yet",
		fewRatings:             "few ratings",
		placeLineUnrated:       "%d. %s — no ratings yet",
		osmShawarmaUncertain:   "Unknown whether shawarma is on the menu",
		osmFirstRatingFmt:      "First rating: %s",
		unratedLine:            "☆ no ratings yet",
		lastRatedSuffix:        " · last <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:            "\n<b>Dishes:</b>",
		placeDishesTitle:       "🍽 <b>Dishes at \"%s\"</b>",
		dishesEmpty:            "\nNo dishes yet — add the first one",
		reviewsTitle:           "\n<b>Reviews:</b>",
		anonymousAuthor:        "Guest",
		metersText:             "%d m",
		kilometersText:         "%d.%d km",
		wPresetGreat:           "😍 Great",
		wPresetOkay:            "🙂 Okay",
		wPresetMeh:             "😕 Meh",
		wBtnRate:               "⭐ Rate",
		wBtnChange:             "✏️ Change",
		wSaving:                "Saving…",
		wSavedPrefix:           "Your rating",
		wDragHint:              "Drag slider →",
		wNearbyHdr:             "📍 Near you",
		wNearbyShortHdr:        "📍 Nearby",
		wNearbyExtHdr:          "📍 Within 10 km",
		wNearbyExtShortHdr:     "📍 10 km",
		wTabPlaces:             "🌯 Places",
		wTabDishes:             "🍽 Dishes",
		wSortNear:              "By distance ↕",
		wSortRating:            "By rating ↕",
		wSortReviews:           "By rating count ↕",
		wListEmpty:             "Nothing yet",
		wLoading:               "Loading…",
		wOpening:               "Opening…",
		wWaitHint:              "Wait a moment…",
		ratingWords:            [3]string{"rating", "ratings", "ratings"},
		placeWords:             [3]string{"place", "places", "places"},
		btnChangeCity:          "Change city",
		btnSkipAddress:         "Skip address",
		btnShareLocation:       "📍 Share location",
		btnRefreshLocation:     "📍 Refresh location",
		btnPublishPlace:        "Publish place",
		pickPlaceCityText:      "Choose the city or type its name. The bot will remember your choice.",
		noPlaceCitiesText:      "The catalog has no cities yet.",
		noPlaceCityMatchesText: "City not found. Try another name.",
		placeLocationStepText:  "To add a pin, select the city first and open the address step.",
		placeDraftExpiredText:  "The draft expired. Start adding the place again.",
		nearbyExpiredText:      "The search expired. Start a new search and share your location again.",
		askPlaceWhereText:      "📍 <b>%s</b>\nEnter the place’s public address or pin the place via 📎 → Location. You can skip the address.",
		publishPlaceText:       "Publish “%s” in <b>%s</b>? The place’s address and pin will be visible to everyone.",
		askNearbyText:          "Tap <b>“📍 Share location”</b> below.\n\nThe bot will find places nearby. It keeps your location in server memory for up to 10 minutes for repeat searches.\n\nYou can also choose a city without sharing your location.",
	},
	domain.LangKA: {
		btnUseCity:             "ძიების ქალაქად არჩევა",
		preferredCitySavedText: "ძიებისა და დამატებისთვის არჩეული ქალაქია <b>%s</b>.",
		welcomeText: "👋 გამარჯობა! მე ვარ <b>შავომეტრი</b> 🌯\n" +
			"გაჩვენებ, სად არის უკეთესი შაურმა\n\n" +
			"📍 დააჭირე <b>ჩემთან ახლოს</b> ქვემოთ\n" +
			"🔍 ან მომწერე ობიექტის სახელი",
		deepLinkMenuHint: "📍 დააჭირე <b>ჩემთან ახლოს</b> ქვემოთ ახლომდებარე შაურმის სანახავად",
		helpText:         "აირჩიე მოქმედება ქვედა მენიუში, მომწერე სახელი ან გააგზავნე მდებარეობა 📍",
		commandHelpText: "🌯 <b>შავომეტრის დახმარება</b>\n\n" +
			"• <b>ძებნა სახელით</b> — უბრალოდ მომწერე ობიექტის ან კერძის სახელი ჩატში\n" +
			"• <b>ინლაინ რეჟიმი</b> — აკრიფე <code>@shavometrbot</code> ნებისმიერ ჩატში ბარათის გასაზიარებლად\n" +
			"• /nearby — საშაურმეები ახლოს მდებარეობით\n" +
			"• /top — ქალაქები და საუკეთესო ობიექტები\n" +
			"• /saved — შენახული ობიექტები «მინდა გავსინჯო»\n" +
			"• /me — შენი პროფილი, შეფასებები და პირველაღმომჩენის ნიშანი\n" +
			"• /add — ახალი ობიექტის დამატება\n" +
			"• /lang — ენის შეცვლა (RU / EN / GE)\n" +
			"• /privacy — მონაცემთა პოლიტიკა და წაშლა\n" +
			"• /cancel — მიმდინარე ნაბიჯის გაუქმება\n\n" +
			"შეფასება იწერება 1.0-დან 5.0-მდე (0.1 ბიჯით), შეგიძლია დაურთო მოკლე მიმოხილვა და ფოტო.",
		privacyText: "🔒 <b>შავომეტრის მონაცემთა პოლიტიკა</b>\n\n" +
			"Mini App რუკის ფონს OpenFreeMap-იდან ტვირთავს. რუკის ფრაგმენტების მოთხოვნებით შეიძლება ეკრანზე ხილული არეალის დადგენა. ღილაკი „ჩემი მდებარეობა“ შენი თანხმობით მდებარეობას მოწყობილობაზე იყენებს. ბოტი რუკის სერვისს მომხმარებლის ზუსტ კოორდინატებს არ აწვდის. ღილაკი „ფეხით მისვლა“ სანავიგაციო სერვისს მხოლოდ ობიექტის მდებარეობას აწვდის. მარშრუტის საწყის წერტილს სერვისი ცალკე ითხოვს.\n\n" +
			"OpenStreetMap-იდან დამატებული ობიექტის ბარათზე ჩანს დარჩენილი შეფასებებიდან ყველაზე ადრეულის თარიღი. თარიღი ავტორის სახელისგან ცალკე ჩანს.\n\n" +
			"ახლომდებარე ობიექტების ძიებისთვის ბოტი მდებარეობას საკუთარ სერვერზე იყენებს და მეხსიერებაში მაქსიმუმ 10 წუთით ინახავს განმეორებითი ძიებისა და შედეგების სანახავად. /cancel მაშინვე შლის მას. არჩეული ქალაქი ინახება შემდეგი ძიებისა და დამატებისთვის. ობიექტის მისამართი და წერტილი დადასტურების შემდეგ გამოჩნდება კატალოგში.\n\nბარათზე ღილაკი «🗑 შეფასების წაშლა» შლის შენს შეფასებას მიმოხილვასა და ფოტოსთან ერთად. /delete_me მონაცემებს სამუშაო ბაზიდან შლის. ბაზაში ასევე ინახება Telegram-ის პროფილის მონაცემები, შეფასების ერთჯერადი შეხსენებები (გაგზავნამდე, გაუქმებამდე ან ობიექტის შეფასებამდე), შეფასებები, მიმოხილვები და საჩივრები. შენი სახელი მიმოხილვებში, პირველაღმომჩენად და ქალაქის ავტორებში ჩანს მხოლოდ მაშინ, თუ ამას პროფილში ჩართავ; ჩართვისას სახელთან ერთად ჩანს ბოტში მიღებული მიღწევების ნიშნები, ხოლო ქალაქის ავტორებში — შეფასებების რაოდენობა. ID-ის შემცველი ტექნიკური ლოგები როტაციისას იშლება. დღიური ლიმიტისთვის ბოტი ინახავს Telegram ID-სა და დროს ახალი შეფასების, ფასის ცვლილებისა და მიმოხილვაში ფოტოს დამატების ან შეცვლისას. წაშლილი შეფასება შეფასებიდან 24 საათის განმავლობაში ლიმიტში ითვლება. აქტივობის თარიღები, მოვლენები და საჩივრები 30 დღის შემდეგ იშლება. ბოტი მიღწევის შეტყობინების ჩანაწერს ანგარიშის წაშლამდე ინახავს, რათა შეტყობინება არ განმეორდეს. გამოქვეყნებული ბარათები კატალოგში პროფილთან კავშირის გარეშე რჩება.\n\nპასუხისმგებელი პირი — კონსტანტინ ალექსანდროვიჩ ტარასოვი, k.a.tarasov@yandex.ru. მონაცემები Google Cloud-ის სერვერზე ინახება, დისკი და მისი სნეპშოტები დაშიფრულია, სნეპშოტები 7 დღემდე ინახება. ამ მისამართზე შეგიძლიათ მოითხოვოთ მონაცემების ასლი, გასწორება ან თანხმობის გაუქმება, პასუხს 30 დღეში მიიღებთ.",
		askDeleteMeText:    "🗑 წავშალოთ შენი პროფილი, არჩეული ქალაქი, შეფასებები, მიმოხილვები და ფოტოს ბმულები?\nეს მოქმედება შეუქცევადია.",
		cmdPrivacyDesc:     "მონაცემთა პოლიტიკა და ანგარიშის წაშლა",
		deletedMeText:      "✅ შენი მონაცემები, შეფასებები და მიმოხილვები წაშლილია.",
		btnDeleteMe:        "🗑 ჩემი მონაცემების წაშლა",
		btnConfirmDeleteMe: "🗑 დიახ, წაშლა სამუდამოდ",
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
		searchEmptyText:    "🔍 «%s»-ით ვერაფერი მოიძებნა.\nვერ იპოვე? დაამატე ობიექტი!",
		searchPlaceUnrated: "• %s (%s) — ჯერ შეფასების გარეშე",

		btnNearby:              "📍 ჩემთან ახლოს",
		btnRetryNearby:         "📍 ხელახლა ძიება",
		btnCities:              "🏙 ქალაქები",
		btnChooseCity:          "🏙 ქალაქის არჩევა",
		chooseCityText:         "აირჩიე ქალაქი ქვემოთ მოცემული სიიდან.",
		nearbyLoadingText:      "ვეძებ ობიექტებს ახლომახლო…",
		btnAdd:                 "➕ ობიექტის დამატება",
		btnLang:                "🌐 ენა",
		btnProfile:             "👤 პროფილი",
		btnTopAuthors:          "🏅 ქალაქის ავტორები",
		btnRateLater:           "🔔 მოგვიანებით შეფასება",
		btnCancelReminder:      "🔕 არ შემახსენო",
		reminderSetText:        "🔔 2 საათში შეგახსენებ «%s»-ის შეფასებას. მხოლოდ ერთ შეტყობინებას გამოგიგზავნი.",
		reminderSetMorningText: "🔔 დილით შეგახსენებ «%s»-ის შეფასებას, ღამით არ შეგაწუხებ. მხოლოდ ერთ შეტყობინებას გამოგიგზავნი.",
		reminderCancelledText:  "🔕 შეხსენება გაუქმებულია",
		reminderText:           "🌯 როგორი იყო «%s»? შეაფასე, სანამ შთაბეჭდილება ახალია.",
		topAuthorsTitle:        "🏅 <b>%s — ავტორები</b>",
		topAuthorsEmpty:        "ჯერ აქ არავინაა.",
		topAuthorsHint:         "სიაში ხვდებიან ისინი, ვინც პროფილში სახელის ჩვენება ჩართო. რიცხვი — ამ ქალაქში ობიექტებისა და კერძების შეფასებებია.",
		btnDeleteRating:        "🗑 შეფასების წაშლა",
		btnConfirmDeleteRating: "🗑 დიახ, წაშალე",
		askDeleteRatingText:    "🗑 წავშალო შენი შეფასება «%s» მიმოხილვასა და ფოტოსთან ერთად?",
		ratingDeletedText:      "🗑 შეფასება წაშლილია",
		btnRate:                "⭐ შეფასება",
		btnAddDish:             "კერძის დამატება",
		btnChangeRating:        "✏️ შეფასების შეცვლა",
		btnUpdatePrice:         "💰 ფასის განახლება",
		btnSetPrice:            "💰 ფასის მითითება",
		btnAllDishesFmt:        "🍽 ყველა კერძი (%d)",
		btnSavePlace:           "შენახვა",
		btnSavedPlace:          "✓ შენახულია",
		btnMyRatings:           "ჩემი შეფასებები",
		btnOpenSaved:           "შენახული",
		btnPublicNameOn:        "🧭 სახელის ჩვენება",
		btnPublicNameOff:       "🙈 სახელის დამალვა",
		btnBackProfile:         "← პროფილზე",
		btnMap:                 "🗺 რუკაზე",
		btnPlacesMap:           "🗺 ობიექტები რუკაზე",
		btnWalk:                "🚶 ფეხით მისვლა",
		btnMore:                "⋯ მეტი",
		btnGoogleReviews:       "⭐ Google Maps",
		btnYandexReviews:       "⭐ Yandex Maps",
		btnYandexReviewsEdit:   "Yandex-ის მიმოხილვების ბმული",
		askYandexReviewsText:   "გამოგზავნეთ სასურველი ფილიალის «მიმოხილვების» ჩანართის ბმული Yandex Maps-ში — სრული მისამართი სახით <code>https://yandex.ru/maps/org/.../.../reviews/</code>.\n\nბმულის მოსაშორებლად გამოგზავნეთ <code>-</code>.",
		phYandexReviews:        "https://yandex.ru/maps/org/…/reviews/",
		yandexUpdatedText:      "Yandex Maps-ის მიმოხილვების ბმული განახლდა.",
		btnBack:                "← ობიექტზე",
		btnBackCityTop:         "← ქალაქის რეიტინგზე",
		btnBackCard:            "← ბარათზე",
		btnBackDishCard:        "← კერძზე",
		btnCancel:              "✖️ გაუქმება",
		btnAllCities:           "ყველა ქალაქი",
		btnShowList:            "სიის ჩვენება",
		btnShare:               "გაზიარება",
		btnOpenInBot:           "🌯 გახსნა შავომეტრში",
		inlineEmptyTitle:       "ვერაფერი მოიძებნა — ობიექტის დამატება",
		inlineEmptyDesc:        "გახსენი შავომეტრი, რომ დაამატო ადგილი ან იპოვო ახლოს",
		inlineEmptyMsg:         "🌯 იპოვე საუკეთესო შაურმა ახლოს, ნახე კერძების შეფასებები და დაამატე ადგილი <b>შავომეტრში</b>!",
		btnReport:              "🚩 გასაჩივრება",
		btnReportClosed:        "🔒 დაიხურა",
		btnReportDuplicate:     "👯 დუბლი",
		btnReportWrongInfo:     "✏️ არასწორი მონაცემები",
		btnReportInappropriate: "🧹 შეუსაბამო მიმოხილვა ან ფოტო",
		btnReview:              "💬 მიმოხილვა / ფოტო",
		btnAddReview:           "💬 დაამატე მიმოხილვა ან ფოტო",
		btnPhoto:               "📷 ფოტო",
		btnHide:                "🙈 დამალვა",
		btnModeration:          "მოდერაცია",
		btnConfirmHide:         "🙈 დიახ, დამალვა",
		btnHideReview:          "🧹 მიმოხილვის დამალვა",
		btnMerge:               "🔀 გაერთიანება",
		btnModOpenPlace:        "🌯 ობიექტის გახსნა",
		btnModOpenDish:         "🍽 კერძის გახსნა",
		btnModUnhidePlace:      "↩️ ობიექტის დაბრუნება",
		btnDupMatchPrefix:      "✅ დიახ, %s",
		duplicatePlacesText:    "🤔 მსგავსი ადგილი ახლოს უკვე შეიძლება იყოს «%s»-ისთვის.\nეს ერთ-ერთი მათგანია?",
		dupOpenedText:          "ვხსნი ობიექტის ბარათს",
		duplicateDishText:      "⚠️ კერძი «%s» აქ უკვე დამატებულია.\nგახსენი შესაფასებლად ან დაწერე სხვა სახელი.",
		dupDishOpenedText:      "ვხსნი კერძის ბარათს",

		askLangText:   "🌐 აირჩიე ინტერფეისის ენა:",
		langSavedText: "✅ ენა შეიცვალა ქართულზე",

		askPlaceNameText:       "📍 %s\n\nრა ჰქვია ობიექტს?",
		askDishNameText:        "რომელი კერძი დავამატოთ «%s»-ში? მაგალითად: <i>კლასიკური შაურმა</i>",
		askDishPriceText:       "რა ღირს «%s»? დაწერე რიცხვი, მაგალითად <i>12.50</i>\nთუ არ იცი — გააგზავნე «-»",
		askUpdateDishPriceText: "რა ღირს ახლა «%s»? დაწერე რიცხვი, მაგალითად <i>12.50</i>",
		askRateText:            "შეაფასე «%s» 1-დან 5-მდე",
		askReviewText:          "💬 დაწერე მოკლე მიმოხილვა (300 სიმბოლომდე) ან გამოაგზავნე შაურმის ფოტო",
		rateLimitText:          "⏳ 24 საათის შეფასებების ლიმიტი ამოიწურა. სცადე მოგვიანებით",
		contributionLimitText:  "⏳ 24 საათის დამატებების, ცვლილებებისა და საჩივრების ლიმიტი ამოიწურა. სცადე მოგვიანებით",
		askMergeTargetText:     "🔀 რომელ ობიექტთან გავაერთიანოთ «%s»?\nშეფასებები და კერძები გადავა, დუბლი დაიმალება",
		mergeNoTargetsText:     "ამ ქალაქში გასაერთიანებელი სხვა ობიექტები არ არის",
		rateSavedText:          "✅ შეფასება %s შენახულია",
		myScoreLine:            "⭐ შენი შეფასება: <b>%s</b>",
		reviewSavedText:        "✅ მიმოხილვა შენახულია",
		placeSavedText:         "✅ ობიექტი დამატებულია. დაწერე პირველი შეფასება!",
		dishSavedText:          "✅ კერძი დამატებულია",
		dishPriceUpdatedText:   "✅ კერძის ფასი განახლდა",
		priceUpdatedLine:       "💰 ფასი განახლდა <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		toastPlaceSaved:        "🔖 დაემატა შენახულებში",
		toastPlaceUnsaved:      "წაიშალა შენახულებიდან",
		savedPlacesTitle:       "🔖 <b>მინდა გავსინჯო</b>",
		savedPlacesEmpty:       "🔖 შენახული ობიექტების სია ჯერ ცარიელია.\nგახსენი ნებისმიერი ობიექტის ბარათი და დააჭირე «შენახვა».",
		pioneerLine:            "🧭 პირველაღმომჩენი: <b>%s</b>%s",
		profileText: "👤 <b>შენი პროფილი შავომეტრში</b>\n\n" +
			"🎖 წოდება: <b>%s</b>%s\n" +
			"🏅 ნიშნები: %s\n" +
			"⭐ შეფასებები: <b>%d</b>\n" +
			"➕ დამატებული ობიექტები: <b>%d</b>\n" +
			"🧭 პირველი შეფასება: <b>%d</b>\n" +
			"🔖 შენახული: <b>%d</b>\n\n" +
			"სახელისა და ნიშნების ჩვენება მიმოხილვებში, პირველაღმომჩენად და ქალაქის ავტორებში: <b>%s</b>",
		rankNames:               [4]string{"დამწყები", "დეგუსტატორი", "მცოდნე", "შაურმის გურუ"},
		nextRankFmt:             " · შემდეგი: «%s» %d შეფასებიდან",
		badgeNames:              [domain.BadgeCount]string{"პირველაღმომჩენი", "ფოტომონადირე", "მიმომხილველი", "მენიუს მცოდნე", "მოგზაური", "კარტოგრაფი"},
		profileBadgesEmpty:      "ჯერ არ გაქვს — პირველმა შეაფასე ობიექტი ან დაურთე ფოტო მიმოხილვას",
		badgeUnlockedOneFmt:     "🎉 <b>ახალი ნიშანი:</b> %s",
		badgeUnlockedManyFmt:    "🎉 <b>ახალი ნიშნები:</b> %s",
		btnComparePlaces:        "⚖️ ობიექტების შედარება",
		compareEmptyText:        "⚖️ შესადარებლად აირჩიე ორი ობიექტი, რომელთა შეფასებების სხვაობა მაქსიმუმ 0,1-ია.",
		compareStaleText:        "ეს შედარება მოძველდა. გახსენი ახალი წყვილი.",
		compareTitle:            "⚖️ <b>სად არის უკეთესი შაურმა?</b>\nაირჩიე ფავორიტი — შენი შეფასებები 0.1-ით დაზუსტდება:",
		btnCompareTieNext:       "🤝 ფრე / სხვა წყვილი",
		compareSavedTitle:       "✅ <b>შეფასებები განახლდა</b>",
		btnCompareNext:          "🔄 შემდეგი წყვილი",
		btnCompareWithMine:      "⚖️ ჩემებთან შედარება",
		rateCompareAskText:      "⚖️ როგორია «<b>%s</b>» «<b>%s</b>»-თან შედარებით (%s, შენი ★<b>%s</b>)?",
		btnCompareBetter:        "😋 უკეთესია",
		btnCompareSameFmt:       "🤝 ასევე (★%s)",
		btnCompareWorse:         "😕 უარესია",
		btnBackNormalRate:       "← ჩვეულებრივ შეფასებაზე",
		rateCompareResultText:   "⚖️ «<b>%s</b>»-ისთვის შენს შეფასებებთან შედარებით გამოდის ★<b>%s</b>.\nშევინახოთ თუ შევცვალოთ 0.1-ით?",
		btnSaveComparedScoreFmt: "✅ ★%s შენახვა",
		pubNameOn:               "ჩართულია",
		pubNameOff:              "გამორთულია",
		toastPubNameOn:          "🧭 სახელის ჩვენება ჩართულია",
		toastPubNameOff:         "🙈 სახელის ჩვენება გამორთულია",
		myRatingsTitle:          "📋 <b>შენი შეფასებები</b>",
		myRatingsEmpty:          "📋 ჯერ შეფასებები არ გაქვს.\nგახსენი ობიექტი და დაწერე პირველი შეფასება!",
		askReportPlaceText:      "🚩 <b>რა პრობლემაა «%s»-ზე?</b>",
		askReportDishText:       "🚩 <b>რა პრობლემაა კერძზე «%s»?</b>",
		reportSavedText:         "🚩 საჩივარი გაეგზავნა მოდერატორებს",
		askHidePlaceText:        "🙈 დავმალოთ ობიექტი «%s» კატალოგიდან?",
		askHideDishText:         "🙈 დავმალოთ კერძი «%s» ობიექტის ბარათიდან?",
		placeHiddenText:         "🙈 ობიექტი დამალულია",
		placeUnhiddenText:       "↩️ ობიექტი დაბრუნდა კატალოგში",
		dishHiddenText:          "🙈 კერძი დამალულია",
		reviewHiddenText:        "🧹 მიმოხილვა დამალულია",
		placeMergedText:         "🔀 ობიექტები გაერთიანდა",
		modReportPlaceText:      "🚩 საჩივარი ობიექტზე «%s» (%s) — %s",
		modReportDishText:       "🚩 საჩივარი კერძზე «%s» (%s) — %s",
		modNewPlaceText:         "🆕 ახალი ობიექტი «%s» (%s)",
		modPhotoPlaceText:       "📷 ახალი ფოტო ობიექტზე «%s» (%s)",
		modPhotoDishText:        "📷 ახალი ფოტო კერძზე «%s» (%s)",
		unsupportedText:         "ეს ქვეყანა ჯერ არ არის მხარდაჭერილი 🙏 უკვე ვიცით მის შესახებ",
		notFoundText:            "ვერ მოიძებნა — შესაძლოა ჩანაწერი დაიმალა",
		internalErrorText:       "დაფიქსირდა შეცდომა, სცადე თავიდან",
		errScoreRange:           "შეფასება უნდა იყოს რიცხვი 1-დან 5-მდე",
		errPriceFormat:          "ფასი უნდა იყოს რიცხვი, მაგალითად 14 ან 12.50",
		errNameEmpty:            "შეიყვანე დასახელება",
		errNameTooLong:          "დასახელება 100 სიმბოლომდე უნდა იყოს",
		errAddressTooLong:       "მისამართი 200 სიმბოლომდე უნდა იყოს",
		errQueryTooLong:         "საძიებო მოთხოვნა 100 სიმბოლომდე უნდა იყოს",
		errDuplicateDish:        "ასეთი კერძი აქ უკვე დამატებულია",
		errReviewEmpty:          "დაწერე მიმოხილვა ან გამოაგზავნე ფოტო",
		errReviewTooLong:        "მიმოხილვა 300 სიმბოლომდე უნდა იყოს",
		errInvalidPhoto:         "ფოტოს მიღება ვერ მოხერხდა",
		errMergeSamePlace:       "აირჩიე სხვა ობიექტი გასაერთიანებლად",
		errInvalidReport:        "აირჩიე საჩივრის მიზეზი ღილაკით",
		errYandexReviewsURL:     "საჭიროა ფილიალის «მიმოხილვების» ჩანართის ბმული სახით https://yandex.ru/maps/org/.../.../reviews/ ან «-» მოსაშორებლად",
		invalidInputText:        "შეამოწმე შეყვანილი მონაცემები",

		nearbyTitle:            "📍 <b>შენთან ახლოს</b>",
		nearbyExtTitle:         "📍 <b>3 კმ-ში ცარიელია — უახლოესი 10 კმ-ში</b>",
		nearbyMapSummaryFmt:    "%s\n\nნაპოვნია %d %s — გახსენი რუკა ან აჩვენე სია ჩატში.",
		nearbyUnratedHint:      "\n\n💡 ახლოს %d %s შეფასების გარეშეა. დაწერე პირველი შეფასება!",
		nearbyEmpty:            "📍 ახლოს ობიექტები ვერ მოიძებნა. აირჩიე ქალაქი ან დაამატე ობიექტი.",
		citiesTitle:            "🏙 <b>ქალაქები</b>\n\nღილაკზე — ობიექტების რაოდენობა და საშუალო შეფასება",
		citiesEmpty:            "🏙 ჯერ არცერთი ქალაქი არ არის.\nგააგზავნე მდებარეობა ან დაამატე პირველი ობიექტი!",
		cityTitle:              "🏆 <b>%s</b>",
		cityMapSummaryFmt:      "🏆 <b>%s</b>\n\nკატალოგშია %d %s — გახსენი რუკა ან აჩვენე სია ჩატში.",
		cityEmpty:              "🏙 <b>%s</b>: ჯერ არ არის ობიექტები.\nიყავი პირველი!",
		cityNoPlaces:           "ჯერ არ არის ობიექტები",
		noRatings:              "ჯერ შეფასების გარეშე",
		fewRatings:             "ცოტა შეფასება",
		placeLineUnrated:       "%d. %s — ჯერ შეფასების გარეშე",
		osmShawarmaUncertain:   "უცნობია, არის თუ არა შაურმა მენიუში",
		osmFirstRatingFmt:      "პირველი შეფასება: %s",
		unratedLine:            "☆ ჯერ შეფასების გარეშე",
		lastRatedSuffix:        " · ბოლო <tg-time unix=\"%d\" format=\"r\">%s</tg-time>",
		dishesTitle:            "\n<b>კერძები:</b>",
		placeDishesTitle:       "🍽 <b>კერძები «%s»-ში</b>",
		dishesEmpty:            "\nკერძები ჯერ არ არის — დაამატე პირველი",
		reviewsTitle:           "\n<b>მიმოხილვები:</b>",
		anonymousAuthor:        "სტუმარი",
		metersText:             "%d მ",
		kilometersText:         "%d.%d კმ",
		wPresetGreat:           "😍 მაგარი",
		wPresetOkay:            "🙂 ნორმალური",
		wPresetMeh:             "😕 ისე რა",
		wBtnRate:               "⭐ შეფასება",
		wBtnChange:             "✏️ შეცვლა",
		wSaving:                "ინახება…",
		wSavedPrefix:           "შენი შეფასება",
		wDragHint:              "გაასრიალე →",
		wNearbyHdr:             "📍 შენთან ახლოს",
		wNearbyShortHdr:        "📍 ახლოს",
		wNearbyExtHdr:          "📍 უახლოესი 10 კმ-ში",
		wNearbyExtShortHdr:     "📍 10 კმ-ში",
		wTabPlaces:             "🌯 ობიექტები",
		wTabDishes:             "🍽 კერძები",
		wSortNear:              "მანძილით ↕",
		wSortRating:            "რეიტინგით ↕",
		wSortReviews:           "შეფასებების რაოდენობით ↕",
		wListEmpty:             "ჯერ ცარიელია",
		wLoading:               "იტვირთება…",
		wOpening:               "იხსნება…",
		wWaitHint:              "მოიცადე…",
		ratingWords:            [3]string{"შეფასება", "შეფასება", "შეფასება"},
		placeWords:             [3]string{"ადგილი", "ადგილი", "ადგილი"},
		btnChangeCity:          "ქალაქის შეცვლა",
		btnSkipAddress:         "მისამართის გარეშე",
		btnShareLocation:       "📍 მდებარეობის გაგზავნა",
		btnRefreshLocation:     "📍 მდებარეობის განახლება",
		btnPublishPlace:        "ობიექტის გამოქვეყნება",
		pickPlaceCityText:      "აირჩიე ქალაქი ან აკრიფე მისი სახელი. ბოტი დაიმახსოვრებს არჩევანს.",
		noPlaceCitiesText:      "კატალოგში ჯერ არ არის ქალაქები.",
		noPlaceCityMatchesText: "ქალაქი ვერ მოიძებნა. სცადე სხვა სახელი.",
		placeLocationStepText:  "წერტილის დასამატებლად ჯერ აირჩიე ქალაქი და გადადი მისამართის ეტაპზე.",
		placeDraftExpiredText:  "მონახაზის ვადა ამოიწურა. თავიდან დაიწყე დამატება.",
		nearbyExpiredText:      "ძიების ვადა ამოიწურა. დაიწყე ახალი ძიება და ხელახლა გააგზავნე მდებარეობა.",
		askPlaceWhereText:      "📍 <b>%s</b>\nმიუთითე ობიექტის საჯარო მისამართი ან მონიშნე ის რუკაზე 📎 → მდებარეობა. შეგიძლია მისამართის გამოტოვება.",
		publishPlaceText:       "გამოვაქვეყნოთ «%s» ქალაქში <b>%s</b>? ობიექტის მისამართი და მდებარეობა ყველასთვის ხილული იქნება.",
		askNearbyText:          "ქვემოთ დააჭირე <b>„📍 მდებარეობის გაგზავნა“</b>.\n\nბოტი ახლომდებარე ობიექტებს იპოვის. განმეორებითი ძიებისთვის მდებარეობა სერვერის მეხსიერებაში მაქსიმუმ 10 წუთით ინახება.\n\nმდებარეობის გაგზავნის გარეშე შეგიძლია ქალაქი აირჩიო.",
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
		if text == t.btnCities || text == t.btnChooseCity {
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

func isProfileButton(text string) bool {
	for _, t := range locales {
		if text == t.btnProfile {
			return true
		}
	}
	return false
}

func isNearbyButton(text string) bool {
	return text == tr(domain.LangRU).btnNearby || text == tr(domain.LangEN).btnNearby || text == tr(domain.LangKA).btnNearby
}

func isCancelButton(text string) bool {
	for _, t := range locales {
		if text == t.btnCancel {
			return true
		}
	}
	return false
}
