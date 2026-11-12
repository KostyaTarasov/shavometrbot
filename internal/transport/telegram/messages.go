package telegram

const (
	welcomeText = "🌯 <b>Шавометр</b> — народный рейтинг шаурмы.\n\n" +
		"📍 <b>Рядом со мной</b> — отправьте геопозицию и увидите оценки поблизости\n" +
		"🏙 <b>Города</b> — где уже есть оценки, а где пока пусто\n" +
		"➕ <b>Добавить заведение</b> — если вашей шаурмы ещё нет"
	helpText      = "Выберите действие в меню снизу или отправьте геопозицию 📍"
	cancelledText = "Отменено"

	statsForbiddenText = "Статистика доступна только администраторам."
	statsText          = "📊 <b>Шавометр в цифрах</b>\n\n" +
		"Всего пользователей: <b>%d</b>\n" +
		"Новые за 7 дней: <b>%d</b> (до этого: %d)\n" +
		"Активные сегодня: <b>%d</b>\n" +
		"Активные за 7 дней: <b>%d</b> (до этого: %d)\n\n" +
		"<b>Добавлено за 7 дней</b>\nЗаведения: %d · блюда: %d · оценки: %d"
	statsSourcesText = "\n\n<b>Топ источников новых пользователей за 7 дней</b>"
	statsSourceLine  = "\n%s: %d"
	statsUntagged    = "Без метки"

	btnNearby    = "📍 Рядом со мной"
	btnCities    = "🏙 Города"
	btnAdd       = "➕ Добавить заведение"
	btnAddHere   = "➕ Добавить заведение здесь"
	btnRate      = "⭐ Оценить"
	btnAddDish   = "➕ Блюдо"
	btnMap       = "🗺 На карте"
	btnBack      = "← К заведению"
	btnCancel    = "✖️ Отмена"
	btnAllCities = "🏙 Все города"
	btnHide      = "🙈 Скрыть"
	btnMerge     = "🔀 Объединить"

	askPlaceWhereText = "Где находится заведение?\n\n" +
		"📎 → <b>Геопозиция</b> — можно выбрать точку на карте или место из списка\n" +
		"или просто напишите адрес, например: <i>Москва, Тверская 7</i>"
	askPlaceNameText   = "📍 %s\n\nКак называется заведение?"
	askDishNameText    = "Какое блюдо добавить в «%s»? Например: <i>Шаурма классическая</i>"
	askDishPriceText   = "Сколько стоит «%s»? Напишите число, например <i>290</i>\nНе знаете — отправьте «-»"
	askRateText        = "Оцените «%s» от 1 до 5\nМожно точнее — просто напишите, например <b>4.4</b>"
	askMergeTargetText = "🔀 С каким заведением объединить «%s»?\nОценки и блюда перенесутся, а дубль скроется"
	mergeNoTargetsText = "В этом городе пока нет других заведений для объединения"
	addressNotFound    = "Не нашёл такой адрес 🤔 Уточните его или отправьте геопозицию через 📎"
	rateSavedText      = "✅ Оценка %s сохранена"
	placeSavedText     = "✅ Заведение добавлено. Поставьте первую оценку!"
	dishSavedText      = "✅ Блюдо добавлено"
	placeHiddenText    = "🙈 Заведение скрыто"
	dishHiddenText     = "🙈 Блюдо скрыто"
	placeMergedText    = "🔀 Заведения объединены"
	unsupportedText    = "Эта страна пока не поддерживается 🙏 Мы уже знаем о ней"
	notFoundText       = "Не нашёл — возможно, запись скрыли"
	geoFailedText      = "Не получилось определить город, попробуйте ещё раз чуть позже"
	internalErrorText  = "Что-то пошло не так, попробуйте ещё раз"
	invalidText        = "⚠️ %s"

	nearbyTitle      = "📍 <b>Рядом с вами</b>"
	nearbyEmptyCity  = "📍 <b>%s</b>: рядом пока никто не оценивал шаурму.\nСтаньте первым!"
	nearbyEmpty      = "📍 Рядом пока никто не оценивал шаурму.\nСтаньте первым!"
	citiesTitle      = "🏙 <b>Города</b>\n\nВ скобках — сколько мест уже оценили"
	citiesEmpty      = "🏙 Пока ни одного города.\nОтправьте геопозицию или добавьте первое заведение!"
	cityTitle        = "🏆 <b>%s</b>"
	cityEmpty        = "🏙 <b>%s</b>: пока нет заведений.\nСтаньте первым!"
	cityNoPlaces     = "пока нет заведений"
	noRatings        = "пока без оценок"
	placeLineRated   = "%d. %s — ★%s (%d)"
	placeLineUnrated = "%d. %s — " + noRatings
	distanceSuffix   = " · %s"
	placeCardTitle   = "🌯 <b>%s</b>"
	placeCardWhere   = "📍 %s"
	ratingLine       = "★ <b>%s</b> · %d %s"
	unratedLine      = "☆ " + noRatings
	dishesTitle      = "\n<b>Блюда:</b>"
	dishesEmpty      = "\nБлюд пока нет — добавьте первое"
	dishLine         = "• %s"
	dishCardTitle    = "🍽 <b>%s</b>"
	dishCardPlace    = "🌯 %s"
	metersText       = "%d м"
	kilometersText   = "%d.%d км"
)

var (
	ratingWords = [3]string{"оценка", "оценки", "оценок"}
	placeWords  = [3]string{"место", "места", "мест"}
)
