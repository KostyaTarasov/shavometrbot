(() => {
  'use strict'

  const $ = id => document.getElementById(id)
  const telegram = () => window.Telegram?.WebApp
  const query = new URLSearchParams(location.search)
  const nearby = query.get('nearby')
  let nearbyMode = query.get('mode') === 'nearby'
    || ['mode', 'city', 'nearby', 'place', 'dish', 'view'].every(key => !query.has(key))
  let isNearbyView = Boolean(nearby) || nearbyMode
  const nearbyZoom = 12
  const knownLocationTTL = 10 * 60 * 1000
  const city = query.get('city')
  const cityName = query.get('cityName') || ''
  const sortParam = query.get('sort') || ''
  const placeParam = Number(query.get('place'))
  const dishParam = Number(query.get('dish'))
  let singlePlaceID = Number.isSafeInteger(placeParam) && placeParam > 0 ? placeParam : 0
  const initialDishID = Number.isSafeInteger(dishParam) && dishParam > 0 ? dishParam : 0
  const language = (query.get('lang') || telegram()?.initDataUnsafe?.user?.language_code || navigator.language).split('-')[0]
  const lang = ['ru', 'en', 'ka'].includes(language) ? language : 'en'

  const text = {
    ru: {
      title: 'Шаурма на карте', placeTitle: 'Карточка заведения',
      backToMap: '← Назад', tabOverview: 'О заведении', tabDishes: 'Блюда',
      allDishes: '← Все блюда',
      searchPh: 'Поиск', searchClear: 'Очистить поиск',
      searchEmpty: 'Ничего не найдено', searchReset: 'Сбросить поиск',
      sortBy: 'Сортировка заведений', sortDistance: 'Расстояние', sortMatches: 'Мэтчи', sortReviews: 'Оценки',
      sortLocationIntro: 'Геопозиция нужна, чтобы посчитать расстояния до заведений на устройстве.',
      sortLocationDenied: 'Для сортировки по расстоянию разреши доступ к геопозиции.',
      onlyConfirmed: 'С шаурмой', onlyConfirmedFull: 'Только с шаурмой в меню', list: 'Список заведений',
      unpinnedHeading: 'Без точки на карте',
      noPinNote: 'Точка на карте не указана.',
      loading: 'Загружаю…', mapLoading: 'Загружаю карту…',
      locationIntro: 'Геопозиция нужна, чтобы найти шаурму рядом. Мы её не сохраняем.',
      chooseCity: 'Выбрать город без геопозиции',
      locating: 'Определяю геопозицию…',
      locationDenied: 'Не удалось получить геопозицию. Разреши доступ к геолокации, выбери город или отправь /nearby в боте.',
      retryLocation: 'Повторить',
      mapError: 'Карта не загрузилась. Заведения и оценки доступны ниже.',
      here: 'Ты здесь',
      myLocation: 'Моё местоположение',
      empty: 'В этой выдаче пока нет заведений.',
      expired: 'Поиск устарел. Вернись в бот и снова нажми «Рядом со мной».',
      unauthorized: 'Открой панель из Telegram-бота.',
      unavailable: 'Не удалось загрузить данные. Попробуй открыть еще раз.',
      cityMissing: 'Город не найден. Выбери другой город в боте.',
      missing: 'Открой панель из города, поиска «Рядом» или карточки в боте.',
      google: 'Google Карты', yandex: 'Яндекс Карты',
      unrated: 'Пока без оценок', uncertain: 'Неизвестно, есть ли шаурма в меню',
      straight: 'по прямой', metres: 'м', kilometres: 'км',
      pioneer: 'Первооткрыватель: {name}',
      saveWant: '☆ Хочу посетить', saveFav: '☆ В избранное', saved: '★ Избранное', savedWant: '★ Хочу посетить',
      ratePlace: 'Оценка заведения', rateDish: 'Оценка блюда',
      myRatingShort: 'Моя оценка', myRatingCompact: 'Моя: {score}',
      rateHintInside: 'Потяни звезду | Оценка 1–5', wasScore: 'Было ★ {score}',
      saveScore: 'Сохранить', deleteScore: 'Удалить',
      saving: 'Сохраняю…', ratingSaved: '✓ Сохранено',
      deleting: 'Удаляю…', ratingDeleted: '✓ Оценка удалена',
      rateAuth: 'Сессия устарела. Открой панель заново из бота.',
      rateMissing: 'Запись не найдена.',
      rateLimit: 'Достигнут дневной лимит.',
      actionInvalid: 'Проверь введенные данные.',
      rateUnavailable: 'Не удалось выполнить запрос. Попробуй еще раз.',
      reviewsTitle: 'Отзывы', reviewsEmpty: 'Пока нет текстовых отзывов.',
      reviewPlaceholder: 'Короткий отзыв (до 300 символов)…',
      reviewSave: 'Сохранить', reviewSaved: '✓ Отзыв сохранен',
      editReview: 'Редактировать', deleteReview: 'Удалить отзыв', deleteDish: 'Удалить блюдо', dishDeleted: '✓ Блюдо удалено', writeReview: '+ Написать отзыв',
      reviewNeedScore: 'Поставь оценку выше, чтобы добавить текстовый отзыв.',
      dishesTitle: 'Блюда', dishesEmpty: 'Блюд пока нет — добавь первое.',
      addDishBtn: '+ Добавить блюдо', dishNameLabel: 'Название блюда', dishNamePh: 'Например, классическая',
      dishPriceLabel: 'Цена (необязательно)', dishPricePh: 'Например, 14', dishAddSubmit: 'Добавить', cancel: 'Отмена',
      dishAdded: '✓ Блюдо добавлено', priceLabel: 'Цена: {price}', noPrice: 'Цена не указана',
      editPrice: 'Изменить цену', setPrice: 'Указать цену', priceSaved: '✓ Цена обновлена',
      priceEditPh: 'Новая цена (или - чтобы очистить)', priceSaveBtn: 'Сохранить цену',
      ariaSlider: 'Шкала оценки от 1.0 до 5.0', addPhoto: 'Добавить фото', photoUploading: 'Загружаю…', openPhoto: 'Открыть фото', clearPhoto: 'Удалить фото', filterAll: 'Все', legendTitle: 'Фильтры', filterRated: 'Оцененные', filterWant: 'Хочу посетить', filterFav: 'Избранное', editPlace: 'Редактировать', deletePlace: 'Удалить место', placeDeleted: '✓ Место удалено',
      discoverTitle: 'Мэтч', rankTitle: 'Сердца и приговоры:',
      discoverHint: 'Подборка посещенных мест',
      swipeCaption: 'Свайпни карточку', swipeLeft: 'Влево — пропустить', swipeRight: 'Вправо — нравится',
      discoverEmpty: 'Пока нет карточек',
      discoverFinished: 'Ты пролистал все карточки',
      discoverMore: 'Оцени ещё заведения, чтобы здесь появились новые карточки.',
      discoverUnavailable: 'Не удалось загрузить подборку. Попробуй еще раз.',
      discoverSaveError: 'Не удалось сохранить выбор.',
      discoverLike: 'Нравится', discoverPass: 'Пропустить', discoverUndo: 'Отменить последний выбор',
      discoverCounts: '❤️ {likes} · × {dislikes}', discoverEntry: '💌 Мэтч', rankLikes: 'Лайки', rankPasses: 'Пропуски', rankMine: 'Мои реакции', rankAll: 'Общий топ', rankFilterAria: 'Фильтр рейтинга', rankCityAria: 'Город',
    },
    en: {
      title: 'Shawarma map', placeTitle: 'Place card',
      backToMap: '← Back', tabOverview: 'Overview', tabDishes: 'Dishes',
      allDishes: '← All dishes',
      searchPh: 'Search places', searchClear: 'Clear search',
      searchEmpty: 'Nothing found', searchReset: 'Reset search',
      sortBy: 'Sort places', sortDistance: 'Distance', sortMatches: 'Matches', sortReviews: 'Ratings',
      sortLocationIntro: 'Your location is used to calculate distances to places on your device.',
      sortLocationDenied: 'Allow location access to sort by distance.',
      onlyConfirmed: 'With shawarma', onlyConfirmedFull: 'Only with shawarma on the menu', list: 'List of places',
      unpinnedHeading: 'Not on the map',
      noPinNote: 'No map pin set yet.',
      loading: 'Loading…', mapLoading: 'Loading the map…',
      locationIntro: 'We only use your location to find shawarma nearby. It isn’t stored.',
      chooseCity: 'Choose a city without location',
      locating: 'Getting your location…',
      locationDenied: 'Could not get your location. Allow location access, choose a city, or send /nearby in the bot.',
      retryLocation: 'Retry',
      mapError: 'Map could not load. Places and rating controls stay available below.',
      here: 'You are here',
      myLocation: 'My location',
      empty: 'There are no places in these results yet.',
      expired: 'This search has expired. Run “Nearby” again in the bot.',
      unauthorized: 'Open this panel from the Telegram bot.',
      unavailable: 'Could not load data. Try opening the panel again.',
      cityMissing: 'City not found. Choose another city in the bot.',
      missing: 'Open this panel from a city, Nearby search, or place card in the bot.',
      google: 'Google Maps', yandex: 'Yandex Maps',
      unrated: 'Not yet rated', uncertain: 'Unknown whether shawarma is on the menu',
      straight: 'straight-line distance', metres: 'm', kilometres: 'km',
      pioneer: 'Pioneer: {name}',
      saveWant: '☆ Want to go', saveFav: '☆ Favorite', saved: '★ Favorite', savedWant: '★ Want to go',
      ratePlace: 'Rate this place', rateDish: 'Rate this dish',
      myRatingShort: 'My rating', myRatingCompact: 'Mine: {score}',
      rateHintInside: 'Drag the star | Rate 1–5', wasScore: 'Was ★ {score}',
      saveScore: 'Save', deleteScore: 'Delete',
      saving: 'Saving…', ratingSaved: '✓ Saved',
      deleting: 'Removing…', ratingDeleted: '✓ Rating removed',
      rateAuth: 'Session expired. Reopen the panel from the bot.',
      rateMissing: 'Item not found.',
      rateLimit: 'Daily limit reached.',
      actionInvalid: 'Please check your input.',
      rateUnavailable: 'Request failed. Try again.',
      reviewsTitle: 'Reviews', reviewsEmpty: 'No text reviews yet.',
      reviewPlaceholder: 'Short review (up to 300 chars)…',
      reviewSave: 'Save', reviewSaved: '✓ Review saved',
      editReview: 'Edit', deleteReview: 'Delete review', deleteDish: 'Delete dish', dishDeleted: '✓ Dish deleted', writeReview: '+ Write review',
      reviewNeedScore: 'Save a score above to write a text review.',
      dishesTitle: 'Dishes', dishesEmpty: 'No dishes yet — add the first one.',
      addDishBtn: '+ Add dish', dishNameLabel: 'Dish name', dishNamePh: 'For example, Classic',
      dishPriceLabel: 'Price (optional)', dishPricePh: 'For example, 14', dishAddSubmit: 'Add dish', cancel: 'Cancel',
      dishAdded: '✓ Dish added', priceLabel: 'Price: {price}', noPrice: 'No price set',
      editPrice: 'Update price', setPrice: 'Set price', priceSaved: '✓ Price updated',
      priceEditPh: 'New price (or - to clear)', priceSaveBtn: 'Save price',
      ariaSlider: 'Rating slider from 1.0 to 5.0', addPhoto: 'Add photo', photoUploading: 'Uploading…', openPhoto: 'Open photo', clearPhoto: 'Remove photo', filterAll: 'All', legendTitle: 'Filter', filterRated: 'Rated', filterWant: 'Want to go', filterFav: 'Favorites', editPlace: 'Edit', deletePlace: 'Delete place', placeDeleted: '✓ Place deleted',
      discoverTitle: 'Match', rankTitle: 'Hearts and verdicts:',
      discoverHint: 'A pick of places you have visited',
      swipeCaption: 'Swipe the card', swipeLeft: 'Left to pass', swipeRight: 'Right to like',
      discoverEmpty: 'No cards yet',
      discoverFinished: 'You’ve seen all the cards',
      discoverMore: 'Rate more places to see new cards here.',
      discoverUnavailable: 'Could not load the deck. Try again.',
      discoverSaveError: 'Could not save your choice.',
      discoverLike: 'Like', discoverPass: 'Pass', discoverUndo: 'Undo last choice', rankMine: 'My reactions', rankAll: 'Top overall', rankFilterAria: 'Rating filter', rankCityAria: 'City',
      discoverCounts: '❤️ {likes} · × {dislikes}', discoverEntry: '💌 Match', rankLikes: 'Likes', rankPasses: 'Passes',
    },
    ka: {
      title: 'შაურმა რუკაზე', placeTitle: 'ობიექტის ბარათი',
      backToMap: '← უკან', tabOverview: 'ობიექტი', tabDishes: 'კერძები',
      allDishes: '← ყველა კერძი',
      searchPh: 'შაურმის ძებნა', searchClear: 'ძებნის გასუფთავება',
      searchEmpty: 'ვერაფერი მოიძებნა', searchReset: 'ძებნის განულება',
      sortBy: 'ობიექტების დალაგება', sortDistance: 'მანძილი', sortMatches: 'მატჩები', sortReviews: 'შეფასებები',
      sortLocationIntro: 'მდებარეობა საჭიროა თქვენს მოწყობილობაზე ობიექტებამდე მანძილის გამოსათვლელად.',
      sortLocationDenied: 'მანძილით დასალაგებლად დაუშვით მდებარეობაზე წვდომა.',
      onlyConfirmed: 'შაურმით', onlyConfirmedFull: 'მხოლოდ მენიუში შაურმით', list: 'ობიექტების სია',
      unpinnedHeading: 'რუკაზე წერტილის გარეშე',
      noPinNote: 'რუკაზე წერტილი მითითებული არ არის.',
      loading: 'იტვირთება…', mapLoading: 'რუკა იტვირთება…',
      locationIntro: 'მდებარეობას მხოლოდ ახლოს შაურმის საპოვნელად ვიყენებთ და არ ვინახავთ.',
      chooseCity: 'ქალაქის არჩევა მდებარეობის გარეშე',
      locating: 'მდებარეობის დადგენა…',
      locationDenied: 'მდებარეობის მიღება ვერ მოხერხდა. დაუშვი წვდომა, აირჩიე ქალაქი ან გაგზავნე /nearby ბოტში.',
      retryLocation: 'თავიდან',
      mapError: 'რუკა ვერ ჩაიტვირთა. ობიექტები და შეფასება ქვემოთაა.',
      here: 'შენ აქ ხარ',
      myLocation: 'ჩემი მდებარეობა',
      empty: 'ამ შედეგებში ობიექტები ჯერ არ არის.',
      expired: 'ძიების ვადა ამოიწურა. ბოტში ისევ აირჩიე „ჩემთან ახლოს“.',
      unauthorized: 'გახსენი პანელი Telegram-ბოტიდან.',
      unavailable: 'მონაცემები ვერ ჩაიტვირთა. სცადე ხელახლა.',
      cityMissing: 'ქალაქი ვერ მოიძებნა. ბოტში სხვა ქალაქი აირჩიე.',
      missing: 'გახსენი პანელი ქალაქიდან, „ჩემთან ახლოს“ ძიებიდან ან ბარათიდან.',
      google: 'Google Maps', yandex: 'Yandex Maps',
      unrated: 'ჯერ შეფასება არ აქვს', uncertain: 'უცნობია, არის თუ არა შაურმა მენიუში',
      straight: 'პირდაპირი მანძილი', metres: 'მ', kilometres: 'კმ',
      pioneer: 'პირველაღმომჩენი: {name}',
      saveWant: '☆ წასვლა მინდა', saveFav: '☆ რჩეულებში', saved: '★ რჩეულები', savedWant: '★ წასვლა მინდა',
      ratePlace: 'ობიექტის შეფასება', rateDish: 'კერძის შეფასება',
      myRatingShort: 'ჩემი შეფასება', myRatingCompact: 'ჩემი: {score}',
      rateHintInside: 'აწელე ვარსკვლავი | შეფასება 1–5', wasScore: 'იყო ★ {score}',
      saveScore: 'შენახვა', deleteScore: 'წაშლა',
      saving: 'ინახება…', ratingSaved: '✓ შენახულია',
      deleting: 'იშლება…', ratingDeleted: '✓ შეფასება წაიშალა',
      rateAuth: 'სესია ამოიწურა. გახსენი პანელი თავიდან ბოტიდან.',
      rateMissing: 'ჩანაწერი ვერ მოიძებნა.',
      rateLimit: 'დღიური ლიმიტი ამოიწურა.',
      actionInvalid: 'შეამოწმე შეყვანილი მონაცემები.',
      rateUnavailable: 'მოთხოვნა ვერ შესრულდა. სცადე ისევ.',
      reviewsTitle: 'მიმოხილვები', reviewsEmpty: 'ტექსტური მიმოხილვა ჯერ არ არის.',
      reviewPlaceholder: 'მოკლე მიმოხილვა (300 სიმბოლომდე)…',
      reviewSave: 'შენახვა', reviewSaved: '✓ მიმოხილვა შენახულია',
      editReview: 'რედაქტირება', deleteReview: 'მიმოხილვის წაშლა', deleteDish: 'კერძის წაშლა', dishDeleted: '✓ კერძი წაიშალა', writeReview: '+ მიმოხილვის დაწერა',
      reviewNeedScore: 'ჯერ დააყენე შეფასება, რომ დაწერო მიმოხილვა.',
      dishesTitle: 'კერძები', dishesEmpty: 'კერძები ჯერ არ არის — დაამატე პირველი.',
      addDishBtn: '+ კერძის დამატება', dishNameLabel: 'კერძის სახელი', dishNamePh: 'მაგალითად, კლასიკური',
      dishPriceLabel: 'ფასი (არასავალდებულო)', dishPricePh: 'მაგალითად, 14', dishAddSubmit: 'დამატება', cancel: 'გაუქმება',
      dishAdded: '✓ კერძი დაემატა', priceLabel: 'ფასი: {price}', noPrice: 'ფასი არ არის მითითებული',
      editPrice: 'ფასის შეცვლა', setPrice: 'ფასის მითითება', priceSaved: '✓ ფასი განახლდა',
      priceEditPh: 'ახალი ფასი (ან - გასასუფთავებლად)', priceSaveBtn: 'ფასის შენახვა',
      ariaSlider: 'შეფასების შკალა 1.0-დან 5.0-მდე', addPhoto: 'ფოტოს დამატება', photoUploading: 'იტვირთება…', openPhoto: 'ფოტოს გახსნა', clearPhoto: 'ფოტოს წაშლა', filterAll: 'ყველა', legendTitle: 'ფილტრი', filterRated: 'შეფასებული', filterWant: 'წასვლა მინდა', filterFav: 'რჩეულები', editPlace: 'რედაქტირება', deletePlace: 'ობიექტის წაშლა', placeDeleted: '✓ ობიექტი წაიშალა',
      discoverTitle: 'სვაიპი', rankTitle: 'გულები და ვერდიქტები:',
      discoverHint: 'მონახულებული ადგილების შერჩევა',
      swipeCaption: 'გადააცურე ბარათი', swipeLeft: 'მარცხნივ — გამოტოვება', swipeRight: 'მარჯვნივ — მომწონს',
      discoverEmpty: 'ბარათები ჯერ არ არის',
      discoverFinished: 'ყველა ბარათი ნახე',
      discoverMore: 'შეაფასე მეტი ობიექტი, რომ აქ ახალი ბარათები გამოჩნდეს.',
      discoverUnavailable: 'ბარათების ჩატვირთვა ვერ მოხერხდა. სცადე თავიდან.',
      discoverSaveError: 'არჩევანის შენახვა ვერ მოხერხდა.',
      discoverLike: 'მომწონს', discoverPass: 'გამოტოვება', discoverUndo: 'ბოლო არჩევანის გაუქმება', rankMine: 'ჩემი რეაქციები', rankAll: 'საერთო ტოპი', rankFilterAria: 'რეიტინგის ფილტრი', rankCityAria: 'ქალაქი',
      discoverCounts: '❤️ {likes} · × {dislikes}', discoverEntry: '💌 სვაიპი', rankLikes: 'მოწონებები', rankPasses: 'გამოტოვებები',
    },
  }[lang]

  const scoreFmt = new Intl.NumberFormat(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 })
  const countFmt = new Intl.NumberFormat(lang)
  const kmFmt = new Intl.NumberFormat(lang, { maximumFractionDigits: 1 })
  const formatDistance = m => m < 1000
    ? countFmt.format(m) + ' ' + text.metres
    : kmFmt.format(m / 1000) + ' ' + text.kilometres
  const svgNS = 'http://www.w3.org/2000/svg'
  const ARC_CX = 130
  const ARC_CY = 132
  const ARC_R = 92
  const ARC_LEN = Math.PI * ARC_R
  const STAR_PATH = 'M12 2.4l2.9 5.9 6.5.9-4.7 4.6 1.1 6.5L12 17.2l-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9z'
  const THUMB_STAR_PATH = 'M 0 -5.6 L 1.65 -1.8 L 5.8 -1.25 L 2.75 1.6 L 3.55 5.65 L 0 3.7 L -3.55 5.65 L -2.75 1.6 L -5.8 -1.25 L -1.65 -1.8 Z'
  const COLOR_STOPS = [
    { t: 0, rgb: [245, 211, 94] },
    { t: 0.34, rgb: [243, 166, 48] },
    { t: 0.68, rgb: [234, 107, 45] },
    { t: 1, rgb: [209, 52, 43] },
  ]
  let raterSeq = 0

  function lerpColor(a, b, f) {
    const r = Math.round(a[0] + (b[0] - a[0]) * f)
    const g = Math.round(a[1] + (b[1] - a[1]) * f)
    const bl = Math.round(a[2] + (b[2] - a[2]) * f)
    return '#' + [r, g, bl].map(v => Math.max(0, Math.min(255, v)).toString(16).padStart(2, '0')).join('')
  }

  function scoreColor(tenths) {
    const t = (Math.max(10, Math.min(50, tenths)) - 10) / 40
    for (let i = 1; i < COLOR_STOPS.length; i++) {
      const s0 = COLOR_STOPS[i - 1]
      const s1 = COLOR_STOPS[i]
      if (t <= s1.t || i === COLOR_STOPS.length - 1) {
        const span = s1.t - s0.t
        const f = span > 0 ? (t - s0.t) / span : 0
        return lerpColor(s0.rgb, s1.rgb, Math.max(0, Math.min(1, f)))
      }
    }
    return lerpColor(COLOR_STOPS[0].rgb, COLOR_STOPS[0].rgb, 0)
  }

  const status = $('status')
  const nearbyActions = $('nearby-actions')
  const retryLocationBtn = $('retry-location')
  const nearbyCityLink = $('nearby-city')
  const stage = $('stage')
  const controlsRow = $('controls-row')
  const searchWrap = $('search-wrap')
  const searchInput = $('search-input')
  const searchClear = $('search-clear')
  const searchEmpty = $('search-empty')
  const searchReset = $('search-reset')
  const filter = $('filter')
  const sortSelect = $('sort-order')
  const sortStatus = $('sort-status')
  const placeRefs = new Map()
  const searchIndex = new Map()
  const launchInitData = new URLSearchParams(location.hash.slice(1)).get('tgWebAppData') || ''
  const getInitData = () => telegram()?.initData || launchInitData || ''
  const panelToken = query.get('t') || ''
  const canInteract = Boolean(getInitData() || panelToken)
  if (panelToken) {
    const cleanURL = new URL(location.href)
    cleanURL.searchParams.delete('t')
    history.replaceState(null, '', cleanURL)
  }
  function requestHeaders() {
    const headers = {}
    const initData = getInitData()
    if (initData) {
      headers['X-Telegram-Init-Data'] = initData
      const ver = String(telegram()?.version || '').trim()
      if (ver) headers['X-Telegram-WebApp-Version'] = ver
    }
    if (panelToken) headers['X-Map-Panel-Token'] = panelToken
    return headers
  }

  const geoLatinMap = {
    'ა': 'a', 'ბ': 'b', 'გ': 'g', 'დ': 'd', 'ე': 'e', 'ვ': 'v', 'ზ': 'z', 'თ': 't', 'ი': 'i', 'კ': 'k',
    'ლ': 'l', 'მ': 'm', 'ნ': 'n', 'ო': 'o', 'პ': 'p', 'ჟ': 'zh', 'რ': 'r', 'ს': 's', 'ტ': 't', 'უ': 'u',
    'ფ': 'p', 'ქ': 'k', 'ღ': 'gh', 'ყ': 'q', 'შ': 'sh', 'ჩ': 'ch', 'ც': 'ts', 'ძ': 'dz', 'წ': 'ts', 'ჭ': 'ch',
    'ხ': 'kh', 'ჯ': 'j', 'ჰ': 'h',
  }
  const geoCyrillicMap = {
    'ა': 'а', 'ბ': 'б', 'გ': 'г', 'დ': 'д', 'ე': 'е', 'ვ': 'в', 'ზ': 'з', 'თ': 'т', 'ი': 'и', 'კ': 'к',
    'ლ': 'л', 'მ': 'м', 'ნ': 'н', 'ო': 'о', 'პ': 'п', 'ჟ': 'ж', 'რ': 'р', 'ს': 'с', 'ტ': 'т', 'უ': 'у',
    'ფ': 'п', 'ქ': 'к', 'ღ': 'г', 'ყ': 'к', 'შ': 'ш', 'ჩ': 'ч', 'ც': 'ц', 'ძ': 'дз', 'წ': 'ц', 'ჭ': 'ч',
    'ხ': 'х', 'ჯ': 'дж', 'ჰ': 'х',
  }
  const hasGeorgianScript = value => /[\u10D0-\u10F0]/.test(value)
  function transliterateGeo(value, table) {
    let out = ''
    for (const ch of value) out += table[ch] || ch
    return out
  }
  function normalizeSearch(value) {
    if (typeof value !== 'string' || !value) return ''
    return value
      .normalize('NFKD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .replace(/[ёэ]/g, 'е')
      .replace(/[^\p{L}\p{N}]+/gu, ' ')
      .trim()
  }
  function parseSearchTokens(raw) {
    const norm = normalizeSearch(raw)
    if (!norm) return []
    return norm.split(' ').filter(Boolean).map(token => {
      if (!hasGeorgianScript(token)) return [token]
      const alts = [token]
      const lat = normalizeSearch(transliterateGeo(token, geoLatinMap))
      const cyr = normalizeSearch(transliterateGeo(token, geoCyrillicMap))
      if (lat && !alts.includes(lat)) alts.push(lat)
      if (cyr && !alts.includes(cyr)) alts.push(cyr)
      return alts
    })
  }
  function buildSearchEntry(place) {
    const rawSources = [place.name, place.en_name]
    if (Array.isArray(place.aliases)) rawSources.push(...place.aliases)
    rawSources.push(place.address)
    if (typeof place.name === 'string' && hasGeorgianScript(place.name)) {
      rawSources.push(transliterateGeo(place.name, geoLatinMap), transliterateGeo(place.name, geoCyrillicMap))
    }
    const variants = []
    const seen = new Set()
    for (const src of rawSources) {
      if (typeof src !== 'string' || !src) continue
      const norm = normalizeSearch(src)
      if (norm && !seen.has(norm)) {
        seen.add(norm)
        variants.push(norm)
      }
      if (src !== place.name && hasGeorgianScript(src)) {
        for (const table of [geoLatinMap, geoCyrillicMap]) {
          const tNorm = normalizeSearch(transliterateGeo(src, table))
          if (tNorm && !seen.has(tNorm)) {
            seen.add(tNorm)
            variants.push(tNorm)
          }
        }
      }
    }
    return { variants, joined: variants.join(' ') }
  }

  let map
  let position
  let userCoords = null
  let locationPromise = null
  let knownNearbyLocation = null
  let knownLocationTimer
  let locateBusy = false
  let cancelMap
  let catalogRequest = 0
  let workspaceCity = null
  let workspaceCityChecked = false
  let cityRefreshPending = false
  let keepCityOnNearby = false
  let nearbyBoundsFitted = false
  let catalogCity = ''
  let singlePlaceCityID = 0
  let chosen = null
  let chosenDetail = null
  let viewMode = singlePlaceID ? 'place' : 'overview'
  let activeTab = initialDishID > 0 ? 'dishes' : 'overview'
  let savedScrollY = 0
  let activeDishID = initialDishID
  let backButtonBound = false
  let backButtonShown = null
  let detailSeq = 0
  let placeRaterPlaceID = 0
  let placeRaterCtrl = null
  let dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
  let pinnedPlaces = []
  let unpinnedPlaces = []
  let hideUncertain = false
  const viewParam = query.get('view')
  let workspaceView = null
  let workspaceDock = null
  let mapStarted = false
  let discoverStarted = false
  const workspaceScroll = new Map()
  const workspaceStatus = new Map()
  const panelFilter = query.get('filter')
  let filterMode = panelFilter === 'want' || panelFilter === 'fav' || panelFilter === 'rated' || panelFilter === 'saved' ? panelFilter : 'all'
  if (viewParam === 'saved') filterMode = 'saved'
  let discoverPlaces = []
  const discoverBatchSize = 20
  let discoverHasMore = false
  let discoverAnimation
  let discoverShown = []
  let discoverIndex = 0
  let discoverLikes = 0
  let discoverDislikes = 0
  let discoverLast = null
  let discoverError = ''
  const swipeHintAccount = telegram()?.initDataUnsafe?.user?.id
  const swipeHintKey = 'shavometr:discover-swipe:v1:' + (Number.isSafeInteger(swipeHintAccount) ? swipeHintAccount : 'device')
  let discoverSwipeLearned = false
  try { discoverSwipeLearned = window.localStorage.getItem(swipeHintKey) === '1' } catch {}
  let discoverCity = cityName || catalogCity || ''
  let discoverCityID = Number.isSafeInteger(Number(city)) && Number(city) > 0 ? Number(city) : 0
  let searchQuery = ''
  let searchTokens = []
  let searchTimer = 0
  let searchRaf = 0
  const sortLabels = { distance: text.sortDistance, matches: text.sortMatches, reviews: text.sortReviews }
  sortSelect.setAttribute('aria-label', text.sortBy)
  const sortOptions = new Map()
  for (const [mode, label] of Object.entries(sortLabels)) {
    const option = document.createElement('option')
    option.value = mode
    option.textContent = label
    sortOptions.set(mode, option)
    sortSelect.append(option)
  }
  let sortMode = isNearbyView ? 'distance' : 'matches'
  if (sortOptions.has(sortParam) && (sortParam !== 'distance' || isNearbyView)) sortMode = sortParam
  const countOf = place => place.count || 0
  const scoreOf = place => countOf(place) ? place.score : 0
  const matchOf = place => ({ likes: Number(place.likes) || 0, dislikes: Number(place.dislikes) || 0 })
  const comparators = {
    distance: (a, b) => (a.distance_m ?? Infinity) - (b.distance_m ?? Infinity),
    matches: (a, b) => {
      const ma = matchOf(a)
      const mb = matchOf(b)
      const activeA = ma.likes || ma.dislikes
      const activeB = mb.likes || mb.dislikes
      if (activeA !== activeB) return activeB ? 1 : -1
      if (!activeA) return countOf(b) - countOf(a) || scoreOf(b) - scoreOf(a)
      return (mb.likes - mb.dislikes) - (ma.likes - ma.dislikes) || mb.likes - ma.likes || countOf(b) - countOf(a)
    },
    reviews: (a, b) => countOf(b) - countOf(a) || scoreOf(b) - scoreOf(a),
  }

  document.documentElement.lang = lang
  document.title = viewParam === 'discover' ? text.discoverTitle : singlePlaceID ? text.placeTitle : text.title

  $('tab-overview').textContent = text.tabOverview
  $('tab-dishes').textContent = text.tabDishes
  $('google-label').textContent = text.google
  $('yandex-label').textContent = text.yandex
  for (const labelText of [text.saveWant, text.saveFav, text.saved, text.savedWant]) {
    const span = document.createElement('span')
    span.textContent = labelText
    $('save-place-sizer').append(span)
  }
  $('dishes-title').textContent = text.dishesTitle
  $('toggle-add-dish').textContent = text.addDishBtn
  $('dish-name-label').textContent = text.dishNameLabel
  $('dish-price-label').textContent = text.dishPriceLabel
  $('dish-name-input').placeholder = text.dishNamePh
  $('dish-price-input').placeholder = text.dishPricePh
  $('dish-add-submit').textContent = text.dishAddSubmit
  $('dish-add-cancel').textContent = text.cancel
  nearbyCityLink.textContent = text.chooseCity
  nearbyCityLink.addEventListener('click', event => {
    const app = telegram()
    if (!getInitData() || typeof app?.openTelegramLink !== 'function') return
    event.preventDefault()
    app.openTelegramLink(nearbyCityLink.href)
  })
  retryLocationBtn.addEventListener('click', () => {
    if (isNearbyView || workspaceCity) return switchToCurrentLocation()
    return loadPlaces()
  })
  searchInput.placeholder = text.searchPh
  searchInput.setAttribute('aria-label', text.searchPh)
  searchClear.setAttribute('aria-label', text.searchClear)
  $('search-empty-text').textContent = text.searchEmpty
  searchReset.textContent = text.searchReset
  const filterLabel = $('filter-label')
  if (filterLabel) filterLabel.textContent = text.onlyConfirmed
  else filter.textContent = text.onlyConfirmed
  filter.setAttribute('aria-label', text.onlyConfirmedFull)
  filter.title = text.onlyConfirmedFull
  $('list').setAttribute('aria-label', text.list)

  function syncControlsRow() {
    if (controlsRow) controlsRow.hidden = searchWrap.hidden
  }

  function syncMapCity(value) {
    const node = $('map-city')
    if (!node) return
    node.textContent = value || ''
    node.hidden = !value
  }

  function syncTelegramBackButton() {
    const app = telegram()
    if (!app?.BackButton) return
    const needBack = workspaceView !== null && workspaceView !== 'discover' && (
      workspaceView !== 'nearby'
      || (!$('selected').hidden && (!singlePlaceID || !$('dish-subview').hidden))
      || ($('places').hidden && !status.hidden)
      || Boolean(singlePlaceID)
      || Array.from(document.querySelectorAll('.inline-form:not([hidden]), .review-form:not([hidden])')).some(node => node.getClientRects().length > 0)
    )
    if (needBack === backButtonShown) return
    backButtonShown = needBack
    try {
      if (needBack) app.BackButton.show?.()
      else app.BackButton.hide?.()
    } catch {
      backButtonShown = null
    }
  }

  new MutationObserver(syncTelegramBackButton).observe(document.body, {
    attributes: true,
    attributeFilter: ['hidden'],
    childList: true,
    subtree: true,
  })

  function setActiveTab(tab) {
    activeTab = tab === 'dishes' ? 'dishes' : 'overview'
    const isDishes = activeTab === 'dishes'
    $('tab-overview').setAttribute('aria-selected', String(!isDishes))
    $('tab-overview').tabIndex = isDishes ? -1 : 0
    $('tab-dishes').setAttribute('aria-selected', String(isDishes))
    $('tab-dishes').tabIndex = isDishes ? 0 : -1
    $('panel-overview').hidden = isDishes
    $('dishes-section').hidden = !isDishes
    syncTelegramBackButton()
  }

  $('tab-overview').addEventListener('click', () => {
    if (activeTab !== 'overview') haptic('selection')
    setActiveTab('overview')
  })
  $('tab-dishes').addEventListener('click', () => {
    if (activeTab !== 'dishes') haptic('selection')
    setActiveTab('dishes')
  })
  $('place-tabs').addEventListener('keydown', event => {
    if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
      event.preventDefault()
      const next = activeTab === 'overview' ? 'dishes' : 'overview'
      haptic('selection')
      setActiveTab(next)
      $(next === 'dishes' ? 'tab-dishes' : 'tab-overview').focus()
    }
  })

  function openOverview() {
    if (singlePlaceID) return
    viewMode = 'overview'
    chosen = null
    chosenDetail = null
    activeDishID = 0
    placeRaterPlaceID = 0
    placeRaterCtrl = null
    $('selected').hidden = true
    $('overview').hidden = false
    for (const [, ref] of placeRefs) {
      ref.listButton.setAttribute('aria-pressed', 'false')
      if (ref.pin) ref.pin.setAttribute('aria-pressed', 'false')
    }
    syncTelegramBackButton()
    window.scrollTo(0, savedScrollY)
    map?.resize()
  }

  function handleTelegramBack() {
    const form = Array.from(document.querySelectorAll('.inline-form:not([hidden]), .review-form:not([hidden])')).find(node => node.getClientRects().length)
    if (form) {
      form.querySelector('.btn-ghost')?.click()
      return
    }
    if (workspaceView !== 'nearby') {
      showWorkspace('nearby')
    } else if (!$('dish-subview').hidden) {
      dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
      activeDishID = 0
      renderDishes()
    } else if (!$('selected').hidden && !singlePlaceID) {
      openOverview()
    } else if ($('places').hidden && !$('status').hidden) {
      try { telegram()?.close?.() } catch {}
    } else if (singlePlaceID) {
      const url = new URL(location.href)
      for (const key of ['place', 'dish', 'view']) url.searchParams.delete(key)
      if (singlePlaceCityID > 0) url.searchParams.set('city', String(singlePlaceCityID))
      if (panelToken) url.searchParams.set('t', panelToken)
      location.assign(url.toString())
    }
  }

  function showWorkspace(next) {
    if (next === workspaceView) return
    const previous = workspaceView
    if (previous) workspaceScroll.set(previous, window.scrollY)
    workspaceView = next
    document.body.dataset.workspace = next
    $('discover-view').hidden = next !== 'discover'
    if ($('add-view')) $('add-view').hidden = next !== 'add'
    if ($('profile-view')) $('profile-view').hidden = next !== 'profile'
    updateStatus()
    if (previous === 'discover') document.removeEventListener('keydown', discoverKeyHandler)
    if (next === 'discover') {
      document.title = text.discoverTitle
      if (!discoverStarted) {
        discoverStarted = true
        loadDiscover()
      } else document.addEventListener('keydown', discoverKeyHandler)
    }
    if (next === 'nearby') {
      document.title = singlePlaceID ? text.placeTitle : text.title
      if (cityRefreshPending) {
        showSelectedCity()
      } else if (!mapStarted) {
        mapStarted = true
        if (previous && !singlePlaceID && !nearby && viewParam !== 'saved') {
          nearbyMode = true
          isNearbyView = true
          sortMode = 'distance'
        }
        loadPlaces()
      } else {
        map?.resize()
      }
    }
    workspaceDock?.show(next)
    if (next === 'add' || next === 'profile') {
      const heading = $(next + '-view')?.querySelector('h1')
      if (heading) document.title = heading.textContent
    }
    if (typeof window.scrollTo === 'function') window.scrollTo(0, workspaceScroll.get(next) || 0)
    syncDiscoverAnimation()
    syncTelegramBackButton()
  }

  function resetCatalog(geolocation) {
    ++catalogRequest
    cancelMap?.()
    cancelMap = null
    position?.remove()
    position = null
    map?.remove()
    map = undefined
    stage.classList.remove('ready')
    stage.hidden = true
    $('places').hidden = true
    $('selected').hidden = true
    detailSeq++
    chosen = chosenDetail = null
    pinnedPlaces = []
    unpinnedPlaces = []
    placeRefs.clear()
    searchIndex.clear()
    clearSearch()
    sortStatus.textContent = ''
    nearbyMode = isNearbyView = geolocation
    keepCityOnNearby = geolocation
    sortMode = geolocation ? 'distance' : 'matches'
    syncMapCity('')
  }

  function showSelectedCity() {
    cityRefreshPending = false
    mapStarted = true
    singlePlaceID = 0
    document.title = text.title
    resetCatalog(false)
    userCoords = null
    locationPromise = null
    return loadPlaces()
  }

  function onCitySaved(selected) {
    if (!selected?.id || !selected.name) return
    workspaceCity = selected
    workspaceCityChecked = true
    cityRefreshPending = true
    if (workspaceView === 'nearby') showSelectedCity()
  }

  async function switchToCurrentLocation() {
    const before = catalogRequest
    const coords = await requestUserLocation()
    if (catalogRequest !== before || cityRefreshPending || workspaceView !== 'nearby') return
    if (!coords) {
      setStatus(text.locationDenied)
      return
    }
    resetCatalog(true)
    locationPromise = Promise.resolve(coords)
    return loadPlaces()
  }

  function changeWorkspaceLanguage(language) {
    const url = new URL(location.href)
    url.searchParams.set('lang', language)
    if (workspaceView !== 'nearby') {
      url.searchParams.set('view', workspaceView)
    } else {
      if (url.searchParams.get('view') !== 'saved') url.searchParams.delete('view')
      if (workspaceCity && !nearbyMode) {
        for (const key of ['mode', 'nearby', 'place', 'dish', 'cityName']) url.searchParams.delete(key)
        url.searchParams.set('city', String(workspaceCity.id))
      } else if (nearbyMode && !singlePlaceID) {
        for (const key of ['nearby', 'place', 'dish', 'city', 'cityName']) url.searchParams.delete(key)
        url.searchParams.set('mode', 'nearby')
      }
    }
    location.assign(url.toString())
  }

  function workspaceURL(view, changes) {
    const url = new URL(location.href)
    for (const key of ['mode', 'view', 'place', 'dish', 'nearby', 'city', 'cityName', 'filter', 'sort']) url.searchParams.delete(key)
    if (view) url.searchParams.set('view', view)
    for (const [key, value] of Object.entries(changes)) if (value) url.searchParams.set(key, String(value))
    if (panelToken) url.searchParams.set('t', panelToken)
    return url
  }

  function connectTelegram() {
    const app = telegram()
    if (!app) return
    const syncTheme = () => {
      if (app.colorScheme === 'dark' || app.colorScheme === 'light') {
        document.documentElement.dataset.theme = app.colorScheme
      }
    }
    syncTheme()
    app.onEvent?.('themeChanged', syncTheme)
    if (!backButtonBound && app.BackButton?.onClick) {
      app.BackButton.onClick(handleTelegramBack)
      backButtonBound = true
    }
    app.ready?.()
    syncTelegramBackButton()
    if (chosen && viewMode === 'place') renderSelectedCard()
  }

  if (telegram()) connectTelegram()
  else document.querySelector('script[src^="https://telegram.org/"]')?.addEventListener('load', connectTelegram, { once: true })

  function haptic(kind = 'selection', style = 'light') {
    const hf = telegram()?.HapticFeedback
    if (!hf) return
    try {
      if (kind === 'impact') {
        if (typeof hf.impactOccurred === 'function') hf.impactOccurred(style)
        else hf.selectionChanged?.()
      } else if (kind === 'notification') {
        hf.notificationOccurred?.(style)
      } else {
        hf.selectionChanged?.()
      }
    } catch {}
  }

  function setStatus(value, scope = 'nearby') {
    workspaceStatus.set(scope, value)
    if (!workspaceView || workspaceView === scope) updateStatus()
  }

  function updateStatus() {
    const value = workspaceStatus.get(workspaceView || 'nearby') || ''
    status.textContent = value
    status.hidden = !value
  }

  function setFeedback(el, msg, state = '') {
    el.dataset.state = state
    el.textContent = msg
  }

  function distanceMetres(lat1, lon1, lat2, lon2) {
    const rad = Math.PI / 180
    const dLat = (lat2 - lat1) * rad
    const dLon = (lon2 - lon1) * rad
    const a = Math.sin(dLat / 2) ** 2 +
      Math.cos(lat1 * rad) * Math.cos(lat2 * rad) * Math.sin(dLon / 2) ** 2
    return Math.round(6371000 * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a)))
  }

  function coordinate(lat, lon) {
    return Number.isFinite(lat) && Math.abs(lat) <= 90 && Number.isFinite(lon) && Math.abs(lon) <= 180
  }

  function rating(item) {
    return item.count > 0 && Number.isInteger(item.score) && item.score >= 10 && item.score <= 50
      ? '★ ' + scoreFmt.format(item.score / 10)
      : ''
  }

  function hasCoordinates(place) {
    return coordinate(place.lat, place.lon)
  }

  const placeName = place => (lang !== 'ka' && place.en_name) ? place.name + ' (' + place.en_name + ')' : place.name

  function renderRange(rangeNode, place, pinned) {
    rangeNode.textContent = ''
    const rated = Boolean(rating(place))
    const rateWrap = document.createElement('span')
    rateWrap.className = rated ? 'list-rating list-col' : 'list-rating'
    if (rated) {
      const star = document.createElement('span')
      star.className = 'list-star'
      star.setAttribute('aria-hidden', 'true')
      star.textContent = '★'
      const scoreText = document.createElement('span')
      scoreText.textContent = scoreFmt.format(place.score / 10)
      rateWrap.append(star, scoreText)
    }
    rangeNode.append(rateWrap)
    const match = matchOf(place)
    const hasMatch = Boolean(match.likes || match.dislikes)
    const matchEl = document.createElement('span')
    matchEl.className = hasMatch ? 'list-dist list-col list-match' : 'list-dist list-match'
    if (hasMatch) {
      matchEl.textContent = '❤️ ' + match.likes + (match.dislikes ? ' ✖️ ' + match.dislikes : '')
    }
    rangeNode.append(matchEl)
    const hasDistance = pinned && Number.isFinite(place.distance_m)
    const distEl = document.createElement('span')
    distEl.className = hasDistance ? 'list-dist list-col list-distance' : 'list-dist list-distance'
    if (hasDistance) {
      distEl.textContent = formatDistance(place.distance_m)
    }
    rangeNode.append(distEl)
    const chevron = document.createElement('span')
    chevron.className = 'list-chevron'
    chevron.setAttribute('aria-hidden', 'true')
    chevron.textContent = '›'
    rangeNode.append(chevron)
  }

  function updatePin(pin, place) {
    pin.textContent = rating(place) || (place.uncertain ? '?' : '●')
    pin.setAttribute('aria-label', [placeName(place), rating(place), place.uncertain ? text.uncertain : ''].filter(Boolean).join(', '))
    pin.classList.remove('pin-saved', 'pin-want', 'pin-rated')
    pin.style.background = ''
    pin.style.color = ''
    const saved = Boolean(place.saved)
    const rated = (place.my_score || 0) > 0
    if (rated && !saved) {
      pin.classList.add('pin-rated')
      pin.style.background = scoreColor(place.my_score)
      pin.style.color = '#fff'
    } else if (saved && rated) {
      pin.classList.add('pin-saved')
    } else if (saved && !rated) {
      pin.classList.add('pin-want')
    }
  }

  function openPhoto(src) {
    const overlay = document.createElement('div')
    overlay.className = 'photo-overlay'
    overlay.setAttribute('role', 'dialog')
    overlay.setAttribute('aria-modal', 'true')
    const img = document.createElement('img')
    img.className = 'photo-overlay-img'
    img.src = src
    img.alt = ''
    const close = () => {
      document.removeEventListener('keydown', onKey)
      overlay.remove()
    }
    const onKey = event => {
      if (event.key === 'Escape') close()
    }
    overlay.append(img)
    overlay.addEventListener('click', close)
    document.addEventListener('keydown', onKey)
    document.body.append(overlay)
  }

  function svgEl(tag, attrs = {}) {
    const node = document.createElementNS(svgNS, tag)
    for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, String(v))
    return node
  }

  function trashIcon(size = 16) {
    const icon = svgEl('svg', {
      width: size,
      height: size,
      viewBox: '0 0 16 16',
      'aria-hidden': 'true',
      fill: 'none',
      stroke: 'currentColor',
      'stroke-width': 1.5,
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
    })
    icon.append(svgEl('path', {
      d: 'M2.5 4.5h11M6 2.5h4M5 4.5v8.5a1 1 0 0 0 1 1h4a1 1 0 0 0 1-1V4.5M6.75 7.25v4M9.25 7.25v4',
    }))
    return icon
  }

  function pencilIcon(size = 14) {
    const icon = svgEl('svg', {
      width: size,
      height: size,
      viewBox: '0 0 16 16',
      'aria-hidden': 'true',
      fill: 'none',
      stroke: 'currentColor',
      'stroke-width': 1.5,
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
    })
    icon.append(svgEl('path', {
      d: 'M11.5 2.5l2 2L6 12l-2.5.5L4 10l7.5-7.5ZM9.5 4.5l2 2',
    }))
    return icon
  }

  async function apiRequest(path, { method = 'GET', search = null, body = null } = {}) {
    const endpoint = new URL(path, location.href)
    if (search) endpoint.search = new URLSearchParams(search)
    const headers = requestHeaders()
    if (body !== null) headers['Content-Type'] = 'application/json'
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)
    try {
      const response = await fetch(endpoint, {
        method,
        mode: 'same-origin',
        cache: 'no-store',
        credentials: 'omit',
        headers,
        body: body !== null ? JSON.stringify(body) : undefined,
        signal: controller.signal,
      })
      if (!response.ok) {
        const err = new Error('http_' + response.status)
        err.status = response.status
        throw err
      }
      return await response.json()
    } finally {
      clearTimeout(timeout)
    }
  }

  async function uploadPhoto(target, file) {
    const form = new FormData()
    if (target.placeId) form.append('place_id', String(target.placeId))
    if (target.dishId) form.append('dish_id', String(target.dishId))
    form.append('photo', file)
    const endpoint = new URL('./api/photo', location.href)
    const headers = requestHeaders()
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 30000)
    try {
      const response = await fetch(endpoint, {
        method: 'POST',
        mode: 'same-origin',
        cache: 'no-store',
        credentials: 'omit',
        headers,
        body: form,
        signal: controller.signal,
      })
      if (!response.ok) {
        const err = new Error('http_' + response.status)
        err.status = response.status
        throw err
      }
      return await response.json()
    } finally {
      clearTimeout(timeout)
    }
  }

  function errorMessage(err, fallback) {
    return ({ 400: text.actionInvalid, 401: text.rateAuth, 404: text.rateMissing, 410: text.expired, 429: text.rateLimit })[err?.status] || fallback
  }

  function showFeedbackSticker(source) {
    const sticker = new Image(160, 160)
    sticker.alt = ''
    sticker.className = 'feedback-sticker'
    sticker.onload = () => {
      document.querySelector('.feedback-sticker')?.remove()
      document.body.append(sticker)
      setTimeout(() => sticker.remove(), 2800)
    }
    sticker.src = source
  }

  function createRater({ container, title, savedScore = 0, initialFeedback = null, deletable = true, onSave, onDelete }) {
    container.textContent = ''
    let confirmed = Number.isInteger(savedScore) && savedScore >= 10 && savedScore <= 50 ? savedScore : 0
    let draft = confirmed || 10
    let interacted = confirmed > 0
    let busy = false
    let lastDragHapticAt = 0
    let flash = initialFeedback?.msg ? { msg: initialFeedback.msg, state: initialFeedback.state || '' } : null
    const raterID = ++raterSeq
    const gradID = 'arc-grad-' + raterID
    const arcGradient = 'url(#' + gradID + ')'

    const head = document.createElement('div')
    head.className = 'rate-head'
    const label = document.createElement('span')
    label.className = 'rate-label'
    label.textContent = title

    const deleteBtn = document.createElement('button')
    deleteBtn.type = 'button'
    deleteBtn.className = 'btn-rate-delete'
    deleteBtn.setAttribute('aria-label', text.deleteScore)
    deleteBtn.append(trashIcon())
    head.append(label)
    if (deletable) head.append(deleteBtn)

    const wrap = document.createElement('div')
    wrap.className = 'rater'

    const gauge = document.createElement('div')
    gauge.className = 'arc-gauge'

    const arcPathD = `M ${ARC_CX - ARC_R} ${ARC_CY} A ${ARC_R} ${ARC_R} 0 0 1 ${ARC_CX + ARC_R} ${ARC_CY}`
    const svg = svgEl('svg', {
      class: 'arc-svg',
      viewBox: '0 0 260 158',
      role: 'slider',
      tabindex: '0',
      'aria-label': title || text.ariaSlider,
      'aria-valuemin': '1',
      'aria-valuemax': '5',
      'aria-valuenow': (draft / 10).toFixed(1),
    })

    const defs = svgEl('defs')
    const grad = svgEl('linearGradient', {
      id: gradID,
      gradientUnits: 'userSpaceOnUse',
      x1: (ARC_CX - ARC_R).toFixed(1),
      y1: '0',
      x2: (ARC_CX + ARC_R).toFixed(1),
      y2: '0',
    })
    const gradStops = [
      svgEl('stop', { offset: '0%', 'stop-color': scoreColor(10) }),
      svgEl('stop', { offset: '55%', 'stop-color': scoreColor(26) }),
      svgEl('stop', { offset: '100%', 'stop-color': scoreColor(40) }),
    ]
    grad.append(...gradStops)
    const hintGradID = 'arc-hint-grad-' + raterID
    const hintGrad = svgEl('linearGradient', { id: hintGradID, gradientUnits: 'userSpaceOnUse' })
    const hintStop0 = svgEl('stop', { offset: '0%', 'stop-opacity': '0.9' })
    const hintStop1 = svgEl('stop', { offset: '100%', 'stop-opacity': '0' })
    hintGrad.append(hintStop0, hintStop1)
    defs.append(grad, hintGrad)
    svg.append(defs)

    const track = svgEl('path', { class: 'arc-track', d: arcPathD })
    const fill = svgEl('path', {
      class: 'arc-fill',
      d: arcPathD,
      stroke: arcGradient,
      'stroke-dasharray': ARC_LEN.toFixed(2),
      'stroke-dashoffset': ARC_LEN.toFixed(2),
    })
    fill.style.stroke = arcGradient
    svg.append(track, fill)

    const ticks = []
    for (let step = 10; step <= 50; step++) {
      const ratio = (step - 10) / 40
      const angle = Math.PI * (1 - ratio)
      const cos = Math.cos(angle)
      const sin = Math.sin(angle)
      const isMajor = step % 10 === 0
      const isHalf = !isMajor && step % 5 === 0
      const rIn = isMajor || isHalf ? ARC_R + 6 : ARC_R + 7
      const rOut = isMajor ? ARC_R + 15 : isHalf ? ARC_R + 12 : ARC_R + 10
      const tick = svgEl('line', {
        class: 'arc-tick ' + (isMajor ? 'arc-tick-major' : isHalf ? 'arc-tick-half' : 'arc-tick-minor'),
        x1: (ARC_CX + rIn * cos).toFixed(1),
        y1: (ARC_CY - rIn * sin).toFixed(1),
        x2: (ARC_CX + rOut * cos).toFixed(1),
        y2: (ARC_CY - rOut * sin).toFixed(1),
      })
      svg.append(tick)
      ticks.push({ step, tick })
    }

    const hintGroup = svgEl('g', { class: 'arc-hint' })
    const hintArc = svgEl('path', { class: 'arc-hint-arc' })
    const hintArrow = svgEl('path', { class: 'arc-hint-arrow' })
    hintGroup.append(hintArc, hintArrow)

    const thumbGroup = svgEl('g', {
      class: 'arc-thumb-group',
      transform: `translate(${ARC_CX}, ${ARC_CY - ARC_R})`,
    })
    const thumb = svgEl('circle', { class: 'arc-thumb', cx: 0, cy: 0, r: 16 })
    const thumbStar = svgEl('path', { class: 'arc-thumb-star', d: THUMB_STAR_PATH, transform: 'scale(1.3)' })
    thumbGroup.append(thumb, thumbStar)

    const insideHint = svgEl('g', { class: 'arc-inside-hint' })
    const hintText = svgEl('text', {
      x: '50%',
      y: '100',
      'text-anchor': 'middle',
      'pointer-events': 'none',
      'dominant-baseline': 'middle',
    })
    insideHint.append(hintText)

    svg.append(hintGroup)

    const pulseDots = []
    for (let i = 0; i < 5; i++) {
      const step = 10 + i * 10
      const ratio = (step - 10) / 40
      const angle = Math.PI * (1 - ratio)
      const rDot = ARC_R
      const dot = svgEl('circle', {
        class: `arc-pulse-dot arc-pulse-dot-${i + 1}`,
        cx: (ARC_CX + rDot * Math.cos(angle)).toFixed(1),
        cy: (ARC_CY - rDot * Math.sin(angle)).toFixed(1),
        r: '9',
        fill: 'var(--surface)',
        'stroke-width': '2.5',
        'data-pulsing': 'false',
        'pointer-events': 'none',
      })
      svg.append(dot)
      pulseDots.push(dot)
    }

    svg.append(thumbGroup, insideHint)

    const readout = document.createElement('div')
    readout.className = 'arc-readout'
    const scoreRow = document.createElement('div')
    scoreRow.className = 'arc-score'
    const numberEl = document.createElement('span')
    numberEl.className = 'arc-number'
    const maxEl = document.createElement('span')
    maxEl.className = 'arc-max'
    maxEl.textContent = '/ 5'
    scoreRow.append(numberEl, maxEl)

    const starsRow = document.createElement('div')
    starsRow.className = 'arc-stars'
    const stars = []
    for (let i = 1; i <= 5; i++) {
      const starBtn = document.createElement('button')
      starBtn.type = 'button'
      starBtn.className = 'arc-star-btn'
      starBtn.setAttribute('aria-label', i + ' / 5')

      const starSvg = svgEl('svg', { class: 'arc-star-svg', viewBox: '0 0 24 24', 'aria-hidden': 'true' })
      const clipID = 'star-clip-' + raterID + '-' + i
      const starGradID = 'star-grad-' + raterID + '-' + i
      const starDefs = svgEl('defs')
      const clip = svgEl('clipPath', { id: clipID })
      const clipRect = svgEl('rect', { x: 0, y: 0, width: 24, height: 24 })
      clip.append(clipRect)
      const starGrad = svgEl('linearGradient', { id: starGradID, x1: '0%', y1: '0%', x2: '100%', y2: '0%' })
      const sStop0 = svgEl('stop', { offset: '0%', 'stop-color': scoreColor(10) })
      const sStop1 = svgEl('stop', { offset: '100%', 'stop-color': scoreColor(50) })
      starGrad.append(sStop0, sStop1)
      starDefs.append(clip, starGrad)
      const starFg = svgEl('path', {
        class: 'arc-star-fg',
        d: STAR_PATH,
        fill: 'url(#' + starGradID + ')',
        'clip-path': 'url(#' + clipID + ')',
      })
      starFg.style.fill = 'url(#' + starGradID + ')'
      starSvg.append(
        starDefs,
        svgEl('path', { class: 'arc-star-bg', d: STAR_PATH }),
        starFg,
      )
      starBtn.append(starSvg)
      starBtn.addEventListener('click', () => {
        if (!busy) {
          interacted = true
          const prevDraft = draft
          setDraft(i * 10, true)
          if (draft === prevDraft) haptic('impact', 'medium')
        }
      })
      starsRow.append(starBtn)
      stars.push({ index: i, btn: starBtn, clipRect, sStop0, sStop1 })
    }

    readout.append(scoreRow, starsRow)
    gauge.append(svg, readout)

    const statusEl = document.createElement('div')
    statusEl.className = 'rater-status'
    statusEl.setAttribute('role', 'status')

    const actionRow = document.createElement('div')
    actionRow.className = 'rater-actions'
    const saveBtn = document.createElement('button')
    saveBtn.type = 'button'
    saveBtn.className = 'btn-save'
    saveBtn.textContent = text.saveScore
    actionRow.append(saveBtn)

    wrap.append(gauge, statusEl, actionRow)
    container.append(head, wrap)

    function setPulsing(on) {
      pulseDots.forEach(d => { d.dataset.pulsing = on ? 'true' : 'false' })
    }

    function buildInsideHint() {
      hintText.textContent = ''
      const lines = String(text.rateHintInside).split(' | ')
      lines.forEach((line, index) => {
        const tspan = svgEl('tspan', {
          x: '50%',
          dy: index === 0 ? '0' : '1.5em',
          'text-anchor': 'middle',
        })
        tspan.textContent = line
        hintText.append(tspan)
      })
    }

    function render() {
      const clamped = Math.max(10, Math.min(50, draft))
      const ratio = (clamped - 10) / 40
      const angle = Math.PI * (1 - ratio)
      const tx = ARC_CX + ARC_R * Math.cos(angle)
      const ty = ARC_CY - ARC_R * Math.sin(angle)
      const tipColor = scoreColor(clamped)
      const unrated = confirmed === 0 && !interacted

      grad.setAttribute('x1', (ARC_CX - ARC_R).toFixed(1))
      grad.setAttribute('y1', '0')
      grad.setAttribute('x2', Math.max(ARC_CX - ARC_R + 1, tx).toFixed(1))
      grad.setAttribute('y2', '0')
      gradStops[0].setAttribute('stop-color', scoreColor(10))
      gradStops[1].setAttribute('stop-color', scoreColor(10 + (clamped - 10) * 0.55))
      gradStops[2].setAttribute('stop-color', tipColor)

      fill.setAttribute('stroke-dashoffset', (ARC_LEN * (1 - ratio)).toFixed(2))
      thumbGroup.setAttribute('transform', `translate(${tx.toFixed(1)}, ${ty.toFixed(1)})`)
      thumbStar.style.fill = tipColor
      thumb.style.stroke = unrated ? `var(--arc-thumb-idle-stroke, ${tipColor})` : tipColor
      svg.setAttribute('aria-valuenow', (clamped / 10).toFixed(1))

      if (interacted || clamped >= 48) {
        hintGroup.dataset.hidden = 'true'
      } else {
        delete hintGroup.dataset.hidden
        const hintFrom = clamped + 3
        const hintTo = Math.min(50, clamped + 7)
        const a1 = Math.PI * (1 - (hintFrom - 10) / 40)
        const a2 = Math.PI * (1 - (hintTo - 10) / 40)
        const x1 = ARC_CX + ARC_R * Math.cos(a1)
        const y1 = ARC_CY - ARC_R * Math.sin(a1)
        const x2 = ARC_CX + ARC_R * Math.cos(a2)
        const y2 = ARC_CY - ARC_R * Math.sin(a2)
        hintArc.setAttribute('d', `M ${x1.toFixed(1)} ${y1.toFixed(1)} A ${ARC_R} ${ARC_R} 0 0 1 ${x2.toFixed(1)} ${y2.toFixed(1)}`)
        hintGrad.setAttribute('x1', x1.toFixed(1))
        hintGrad.setAttribute('y1', y1.toFixed(1))
        hintGrad.setAttribute('x2', x2.toFixed(1))
        hintGrad.setAttribute('y2', y2.toFixed(1))
        hintStop0.setAttribute('stop-color', scoreColor(clamped + 2))
        hintStop1.setAttribute('stop-color', 'var(--muted)')
        const txDir = Math.sin(a2)
        const tyDir = Math.cos(a2)
        const nx = Math.cos(a2)
        const ny = -Math.sin(a2)
        const ax1 = x2 - txDir * 7 + nx * 4
        const ay1 = y2 - tyDir * 7 + ny * 4
        const ax2 = x2 - txDir * 7 - nx * 4
        const ay2 = y2 - tyDir * 7 - ny * 4
        hintArrow.setAttribute('d', `M ${ax1.toFixed(1)} ${ay1.toFixed(1)} L ${x2.toFixed(1)} ${y2.toFixed(1)} L ${ax2.toFixed(1)} ${ay2.toFixed(1)}`)
        hintArc.style.stroke = 'url(#' + hintGradID + ')'
        hintArrow.style.stroke = scoreColor(Math.min(50, clamped + 6))
      }

      if (unrated) {
        insideHint.removeAttribute('hidden')
        buildInsideHint()
        readout.hidden = true
        starsRow.hidden = true
        setPulsing(true)
      } else {
        insideHint.setAttribute('hidden', 'true')
        readout.hidden = false
        starsRow.hidden = false
        setPulsing(false)
      }

      const scoreFloat = clamped / 10
      const formatted = scoreFmt.format(scoreFloat)
      numberEl.textContent = formatted

      for (const { step, tick } of ticks) {
        const reached = step <= clamped
        tick.style.stroke = reached ? arcGradient : ''
        if (reached) tick.dataset.active = 'true'
        else delete tick.dataset.active
      }

      const nearest = Math.round(clamped / 10) * 10
      pulseDots.forEach((dot, idx) => {
        const step = 10 + idx * 10
        const reached = step <= clamped
        const active = reached && svg.dataset.dragging === 'true' && step === nearest
        dot.style.stroke = active ? 'var(--star-gold)' : (reached ? arcGradient : '')
        dot.style.opacity = active ? '1' : ''
      })

      for (const { index, btn, clipRect, sStop0, sStop1 } of stars) {
        const fillFrac = Math.max(0, Math.min(1, scoreFloat - (index - 1)))
        clipRect.setAttribute('width', (fillFrac * 24).toFixed(2))
        const starStart = 10 + ((clamped - 10) * (index - 1)) / 5
        const starEnd = 10 + ((clamped - 10) * index) / 5
        sStop0.setAttribute('stop-color', scoreColor(starStart))
        sStop1.setAttribute('stop-color', scoreColor(starEnd))
        btn.disabled = busy
      }

      if (flash?.msg) {
        setFeedback(statusEl, flash.msg, flash.state)
      } else if (confirmed > 0 && clamped === confirmed) {
        setFeedback(statusEl, text.myRatingShort)
      } else if (confirmed > 0) {
        setFeedback(statusEl, text.wasScore.replace('{score}', scoreFmt.format(confirmed / 10)))
      } else {
        setFeedback(statusEl, '')
      }

      if (confirmed === 0) {
        deleteBtn.dataset.hidden = 'true'
        deleteBtn.disabled = true
        deleteBtn.tabIndex = -1
      } else {
        delete deleteBtn.dataset.hidden
        deleteBtn.disabled = busy
        deleteBtn.tabIndex = 0
      }
      saveBtn.disabled = busy
    }

    function setDraft(next, emitHaptic, { drag = false } = {}) {
      const clamped = Math.max(10, Math.min(50, Math.round(next)))
      const prevDraft = draft
      if (clamped !== prevDraft) {
        draft = clamped
        flash = null
        if (emitHaptic) {
          const now = Date.now()
          const crossedWhole = Math.floor(prevDraft / 10) !== Math.floor(clamped / 10) || clamped % 10 === 0
          if (crossedWhole) {
            haptic('impact', 'medium')
            lastDragHapticAt = now
          } else if (!drag) {
            haptic('impact', 'light')
          } else if (now - lastDragHapticAt >= 45) {
            haptic('impact', 'light')
            lastDragHapticAt = now
          }
        }
      }
      render()
    }

    function scoreFromPointer(event) {
      const rect = svg.getBoundingClientRect()
      if (!rect || !rect.width || !rect.height) return draft
      const x = ((event.clientX - rect.left) / rect.width) * 260
      const y = ((event.clientY - rect.top) / rect.height) * 158
      const angle = Math.atan2(ARC_CY - y, x - ARC_CX)
      let ratio
      if (angle >= 0) {
        ratio = 1 - Math.min(Math.PI, Math.max(0, angle)) / Math.PI
      } else {
        ratio = x >= ARC_CX ? 1 : 0
      }
      return 10 + Math.round(ratio * 40)
    }

    let dragging = false
    const onWindowBlur = () => stopDrag()
    function stopDrag(event) {
      if (!dragging) return
      dragging = false
      delete svg.dataset.dragging
      thumb.setAttribute('r', '16')
      window.removeEventListener('blur', onWindowBlur)
      if (event?.pointerId !== undefined) {
        try { svg.releasePointerCapture?.(event.pointerId) } catch {}
      }
      render()
    }

    svg.addEventListener('touchstart', event => { event.preventDefault() }, { passive: false })
    svg.addEventListener('touchmove', event => { event.preventDefault() }, { passive: false })
    svg.addEventListener('pointerdown', event => {
      if (busy) return
      event.preventDefault()
      dragging = true
      interacted = true
      svg.dataset.dragging = 'true'
      thumb.setAttribute('r', '17.5')
      window.addEventListener('blur', onWindowBlur)
      try { svg.setPointerCapture?.(event.pointerId) } catch {}
      const prevDraft = draft
      setDraft(scoreFromPointer(event), true)
      if (draft === prevDraft) haptic('impact', 'light')
    })
    svg.addEventListener('pointermove', event => {
      if (!dragging || busy) return
      interacted = true
      setDraft(scoreFromPointer(event), true, { drag: true })
    })
    svg.addEventListener('pointerup', stopDrag)
    svg.addEventListener('pointercancel', stopDrag)

    svg.addEventListener('keydown', event => {
      if (busy) return
      if (event.key === 'ArrowRight' || event.key === 'ArrowUp') {
        event.preventDefault()
        interacted = true
        setDraft(draft + 1, true)
      } else if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') {
        event.preventDefault()
        interacted = true
        setDraft(draft - 1, true)
      } else if (event.key === 'Home') {
        event.preventDefault()
        interacted = true
        setDraft(10, true)
      } else if (event.key === 'End') {
        event.preventDefault()
        interacted = true
        setDraft(50, true)
      }
    })

    saveBtn.addEventListener('click', async () => {
      if (busy) return
      busy = true
      flash = { msg: text.saving, state: '' }
      render()
      try {
        const result = await onSave(draft)
        if (Number.isInteger(result?.my_score) && result.my_score >= 10) {
          confirmed = result.my_score
          draft = result.my_score
        } else {
          confirmed = draft
        }
        if (confirmed >= 10 && confirmed <= 12) showFeedbackSticker('./low-rating.webp')
        if (confirmed >= 28 && confirmed <= 32) showFeedbackSticker('./mid-rating.webp')
        if (confirmed === 50) showFeedbackSticker('./top-rating.webp')
        flash = { msg: text.ratingSaved, state: 'saved' }
        haptic('notification', 'success')
      } catch (err) {
        flash = { msg: errorMessage(err, text.rateUnavailable), state: 'error' }
        haptic('notification', 'error')
      } finally {
        busy = false
        render()
      }
    })

    deleteBtn.addEventListener('click', async () => {
      if (busy || !confirmed) return
      busy = true
      flash = { msg: text.deleting, state: '' }
      render()
      try {
        await onDelete()
        confirmed = 0
        draft = 10
        interacted = false
        flash = { msg: text.ratingDeleted, state: 'saved' }
        haptic('notification', 'success')
      } catch (err) {
        flash = { msg: errorMessage(err, text.rateUnavailable), state: 'error' }
        haptic('notification', 'error')
      } finally {
        busy = false
        render()
      }
    })

    render()
    return {
      syncSaved(nextScore) {
        confirmed = Number.isInteger(nextScore) && nextScore >= 10 && nextScore <= 50 ? nextScore : 0
        if (confirmed > 0) {
          draft = confirmed
          interacted = true
        }
        render()
      },
      setFeedback(msg, state) {
        flash = msg ? { msg, state: state || '' } : null
        render()
      },
    }
  }

  function renderReviewsBlock({ container, reviews, canRate, hasScore, onSubmit, onDelete, photoTarget = null, onPhoto, onClearPhoto }) {
    container.textContent = ''
    const head = document.createElement('div')
    head.className = 'subpanel-head'
    const h3 = document.createElement('h3')
    const list = Array.isArray(reviews) ? reviews : []
    h3.textContent = list.length ? text.reviewsTitle + ' (' + countFmt.format(list.length) + ')' : text.reviewsTitle
    head.append(h3)
    container.append(head)

    function createReviewForm({ initialText = '', onCancel }) {
      const form = document.createElement('form')
      form.className = 'review-form'
      const area = document.createElement('textarea')
      area.className = 'review-textarea'
      area.maxLength = 300
      area.placeholder = text.reviewPlaceholder
      area.setAttribute('aria-label', text.reviewPlaceholder)
      area.value = initialText
      const foot = document.createElement('div')
      foot.className = 'review-form-foot'
      const charCount = document.createElement('span')
      charCount.className = 'char-count'
      charCount.textContent = initialText.length + '/300'
      const btns = document.createElement('div')
      btns.className = 'review-form-btns'
      const submitBtn = document.createElement('button')
      submitBtn.type = 'submit'
      submitBtn.className = 'btn-save'
      submitBtn.textContent = text.reviewSave
      const cancelBtn = document.createElement('button')
      cancelBtn.type = 'button'
      cancelBtn.className = 'btn-ghost'
      cancelBtn.textContent = text.cancel
      btns.append(submitBtn, cancelBtn)
      const feedback = document.createElement('p')
      feedback.className = 'form-feedback'
      feedback.setAttribute('role', 'status')
      foot.append(charCount, btns)
      form.append(area, foot, feedback)

      area.addEventListener('input', () => {
        charCount.textContent = area.value.length + '/300'
      })
      cancelBtn.addEventListener('click', () => onCancel())
      form.addEventListener('submit', async event => {
        event.preventDefault()
        const clean = area.value.trim()
        if (!clean) return
        submitBtn.disabled = true
        cancelBtn.disabled = true
        setFeedback(feedback, text.saving)
        try {
          await onSubmit(clean)
        } catch (err) {
          setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
          submitBtn.disabled = false
          cancelBtn.disabled = false
        }
      })
      return { form, area }
    }

    if (list.length) {
      const ul = document.createElement('ul')
      ul.className = 'reviews-list'
      for (const rv of list) {
        const li = document.createElement('li')
        li.className = 'review-item'
        const renderItemView = () => {
          li.textContent = ''
          const meta = document.createElement('div')
          meta.className = 'review-meta'
          const author = document.createElement('span')
          author.textContent = rv.author || 'Anonymous'
          const right = document.createElement('div')
          right.className = 'review-head-right'
          const rvScore = document.createElement('span')
          rvScore.className = 'review-score'
          rvScore.textContent = '★ ' + scoreFmt.format((rv.score || 0) / 10)
          right.append(rvScore)
          if (rv.mine && canRate && hasScore) {
            const editBtn = document.createElement('button')
            editBtn.type = 'button'
            editBtn.className = 'btn-edit-inline'
            editBtn.title = text.editReview
            editBtn.setAttribute('aria-label', text.editReview)
            editBtn.append(pencilIcon(14))
            editBtn.addEventListener('click', () => {
              li.textContent = ''
              const { form, area } = createReviewForm({
                initialText: rv.text || '',
                onCancel: renderItemView,
              })
              li.append(form)
              area.focus()
            })
            right.append(editBtn)
          }
          if (rv.mine && rv.text && canRate && onDelete) {
            const delBtn = document.createElement('button')
            delBtn.type = 'button'
            delBtn.className = 'btn-edit-inline btn-delete-inline'
            delBtn.title = text.deleteReview
            delBtn.setAttribute('aria-label', text.deleteReview)
            delBtn.append(trashIcon(14))
            delBtn.addEventListener('click', async () => {
              delBtn.disabled = true
              try {
                await onDelete()
              } catch (err) {
                delBtn.disabled = false
              }
            })
            right.append(delBtn)
          }
          meta.append(author, right)
          li.append(meta)
          const reviewBody = document.createElement('div')
          reviewBody.className = 'review-body'
          if (rv.photo_file_id) {
            const src = './api/photo?file_id=' + encodeURIComponent(rv.photo_file_id)
            const row = document.createElement('div')
            row.className = 'review-photo-row'
            const thumb = document.createElement('button')
            thumb.type = 'button'
            thumb.className = 'review-photo-thumb'
            thumb.setAttribute('aria-label', text.openPhoto)
            const img = document.createElement('img')
            img.className = 'review-photo'
            img.src = src
            img.alt = ''
            img.loading = 'lazy'
            let clearBtn = null
            img.addEventListener('error', () => {
              thumb.hidden = true
              if (clearBtn) clearBtn.classList.add('shown')
            })
            thumb.append(img)
            row.append(thumb)
            if (rv.mine && onClearPhoto) {
              clearBtn = document.createElement('button')
              clearBtn.type = 'button'
              clearBtn.className = 'btn-edit-inline btn-delete-inline review-clear-photo'
              clearBtn.classList.add('shown')
              clearBtn.title = text.clearPhoto
              clearBtn.setAttribute('aria-label', text.clearPhoto)
              clearBtn.append(trashIcon(14))
              clearBtn.addEventListener('click', async () => {
                clearBtn.disabled = true
                try {
                  await onClearPhoto()
                } catch (err) {
                  clearBtn.disabled = false
                }
              })
              row.append(clearBtn)
            }
            thumb.addEventListener('click', () => {
              if (clearBtn) clearBtn.classList.toggle('shown')
              openPhoto(src)
            })
            reviewBody.append(row)
          }
          if (rv.text) {
            const body = document.createElement('p')
            body.className = 'review-text'
            body.textContent = rv.text
            reviewBody.append(body)
          }
          li.append(reviewBody)
        }
        renderItemView()
        ul.append(li)
      }
      container.append(ul)
    } else {
      const empty = document.createElement('p')
      empty.className = 'muted-note'
      empty.textContent = text.reviewsEmpty
      container.append(empty)
    }

    if (!canRate) return
    if (!hasScore) {
      const hint = document.createElement('p')
      hint.className = 'muted-note'
      hint.textContent = text.reviewNeedScore
      container.append(hint)
      return
    }

    if (canRate && hasScore && photoTarget) {
      const photoWrap = document.createElement('div')
      photoWrap.className = 'photo-upload'
      const btn = document.createElement('button')
      btn.type = 'button'
      btn.className = 'chip-action review-photo-btn'
      btn.textContent = text.addPhoto
      const input = document.createElement('input')
      input.type = 'file'
      input.accept = 'image/jpeg,image/png,image/webp'
      input.hidden = true
      input.addEventListener('change', async () => {
        const file = input.files && input.files[0]
        if (!file) return
        btn.disabled = true
        btn.textContent = text.photoUploading
        try {
          const resp = await uploadPhoto(photoTarget, file)
          if (Array.isArray(resp?.reviews) && onPhoto) onPhoto(resp.reviews)
        } catch (err) {
          btn.disabled = false
          btn.textContent = text.addPhoto
        }
        input.value = ''
      })
      btn.addEventListener('click', () => input.click())
      photoWrap.append(btn, input)
      container.append(photoWrap)
    }

    const myReview = list.find(rv => rv.mine)
    if (myReview) return

    const writeSlot = document.createElement('div')
    const showWriteButton = () => {
      writeSlot.textContent = ''
      const writeBtn = document.createElement('button')
      writeBtn.type = 'button'
      writeBtn.className = 'chip-action review-write-btn'
      writeBtn.textContent = text.writeReview
      writeBtn.addEventListener('click', () => {
        writeSlot.textContent = ''
        const { form, area } = createReviewForm({
          initialText: '',
          onCancel: showWriteButton,
        })
        writeSlot.append(form)
        area.focus()
      })
      writeSlot.append(writeBtn)
    }
    showWriteButton()
    container.append(writeSlot)
  }

  function externalMapURLs(place, detail) {
    const pinned = hasCoordinates(place)
    const cityName = detail?.city || catalogCity || ''
    const google = new URL('https://www.google.com/maps/search/')
    if (pinned) {
      google.search = new URLSearchParams({ api: '1', query: place.lat + ',' + place.lon })
    } else {
      const queryText = cityName ? place.name + ', ' + cityName : place.name
      google.search = new URLSearchParams({ api: '1', query: queryText })
    }

    let yandexHref = detail?.yandex_reviews_url || ''
    if (!yandexHref) {
      const yandex = new URL('https://yandex.ru/maps/')
      if (pinned) {
        const coords = place.lon + ',' + place.lat
        yandex.search = new URLSearchParams({
          ll: coords,
          z: '17',
          'whatshere[point]': coords,
          'whatshere[zoom]': '17',
        })
      } else {
        const parts = [place.name, place.address, cityName].filter(Boolean)
        yandex.search = new URLSearchParams({ text: parts.join(', ') })
      }
      yandexHref = yandex.toString()
    }
    return { googleHref: google.toString(), yandexHref }
  }

  function updateBookmarkButton(place) {
    const btn = $('save-place')
    const canSave = canInteract
    btn.hidden = !canSave
    if (!canSave) return
    const saved = Boolean(chosenDetail ? chosenDetail.saved : place.saved)
    const rated = (place.my_score || 0) > 0
    btn.setAttribute('aria-pressed', String(saved))
    btn.classList.toggle('is-want', saved && !rated)
    const label = saved ? (rated ? text.saved : text.savedWant) : (rated ? text.saveFav : text.saveWant)
    $('save-place-label').textContent = label
    btn.setAttribute('aria-label', label)
  }

  function syncPlaceInCatalog(updated) {
    if (!Number.isInteger(updated?.id)) return
    const place = pinnedPlaces.concat(unpinnedPlaces).find(p => p.id === updated.id)
      || (chosen?.id === updated.id ? chosen : null)
    if (!place) return
    if (Number.isInteger(updated.score)) place.score = updated.score
    if (Number.isInteger(updated.count)) place.count = updated.count
    if (Number.isInteger(updated.my_score)) place.my_score = updated.my_score
    if (typeof updated.uncertain === 'boolean') place.uncertain = updated.uncertain
    if (typeof updated.name === 'string') place.name = updated.name
    if (typeof updated.address === 'string') place.address = updated.address
    if (updated.lat != null) place.lat = updated.lat
    if (updated.lon != null) place.lon = updated.lon
    if (typeof updated.saved === 'boolean') place.saved = updated.saved
    const ref = placeRefs.get(place.id)
    if (ref) {
      renderRange(ref.listRange, place, hasCoordinates(place))
      if (ref.pin) updatePin(ref.pin, place)
    }
    if (!singlePlaceID) {
      applyFilter()
      sortList()
    }
  }

  function renderDishSubview(dish, canRate) {
    const subview = $('dish-subview')
    subview.textContent = ''

    const head = document.createElement('div')
    head.className = 'dish-subview-head'
    const backBtn = document.createElement('button')
    backBtn.type = 'button'
    backBtn.className = 'back-btn'
    backBtn.textContent = text.allDishes
    backBtn.addEventListener('click', () => {
      dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
      activeDishID = 0
      renderDishes()
    })
    const title = document.createElement('h3')
    title.className = 'dish-subview-title'
    title.tabIndex = -1
    title.textContent = dish.name
    const titleRow = document.createElement('div')
    titleRow.className = 'dish-title-row'
    titleRow.append(title)
    if (canRate && dish.mine) {
      const delBtn = document.createElement('button')
      delBtn.type = 'button'
      delBtn.className = 'btn-rate-delete'
      delBtn.title = text.deleteDish
      delBtn.setAttribute('aria-label', text.deleteDish)
      delBtn.append(trashIcon())
      delBtn.addEventListener('click', async () => {
        delBtn.disabled = true
        try {
          await apiRequest('./api/dish', {
            method: 'DELETE',
            search: { dish_id: String(dish.id) },
          })
          dishFeedbackFlash = { dishID: 0, msg: text.dishDeleted, state: 'saved' }
          if (Array.isArray(chosenDetail?.dishes)) {
            chosenDetail.dishes = chosenDetail.dishes.filter(item => item.id !== dish.id)
          }
          activeDishID = 0
          renderDishes()
          await refreshPlaceDetail(chosen.id, { preserveDish: 0 })
        } catch (err) {
          delBtn.disabled = false
        }
      })
      titleRow.append(delBtn)
    }
    head.append(backBtn, titleRow)
    subview.append(head)

    const priceBar = document.createElement('div')
    priceBar.className = 'dish-price-bar'
    const priceText = document.createElement('span')
    priceText.className = 'dish-price-text'
    priceText.textContent = dish.price ? text.priceLabel.replace('{price}', dish.price) : text.noPrice
    priceBar.append(priceText)

    let priceForm
    if (canRate) {
      const editPriceBtn = document.createElement('button')
      editPriceBtn.type = 'button'
      editPriceBtn.className = 'chip-action'
      editPriceBtn.textContent = dish.price ? text.editPrice : text.setPrice
      editPriceBtn.setAttribute('aria-controls', 'dish-price-form')
      editPriceBtn.setAttribute('aria-expanded', 'false')
      priceBar.append(editPriceBtn)

      priceForm = document.createElement('form')
      priceForm.className = 'inline-form'
      priceForm.id = 'dish-price-form'
      priceForm.hidden = true
      const priceInput = document.createElement('input')
      priceInput.type = 'text'
      priceInput.maxLength = 32
      priceInput.inputMode = 'decimal'
      priceInput.placeholder = text.priceEditPh
      priceInput.setAttribute('aria-label', text.dishPriceLabel)
      const pfActions = document.createElement('div')
      pfActions.className = 'inline-form-actions'
      const pfSubmit = document.createElement('button')
      pfSubmit.type = 'submit'
      pfSubmit.className = 'btn-save'
      pfSubmit.textContent = text.priceSaveBtn
      const pfCancel = document.createElement('button')
      pfCancel.type = 'button'
      pfCancel.className = 'btn-ghost'
      pfCancel.textContent = text.cancel
      const pfFeedback = document.createElement('p')
      pfFeedback.className = 'form-feedback'
      pfFeedback.setAttribute('role', 'status')
      pfActions.append(pfSubmit, pfCancel)
      priceForm.append(priceInput, pfActions, pfFeedback)

      editPriceBtn.addEventListener('click', () => {
        priceForm.hidden = !priceForm.hidden
        editPriceBtn.setAttribute('aria-expanded', String(!priceForm.hidden))
        if (!priceForm.hidden) {
          priceInput.value = (dish.price || '').match(/^\d+(?:[.,]\d+)?/)?.[0] || ''
          setFeedback(pfFeedback, '')
          priceInput.focus()
        }
      })
      const closePrice = () => {
        priceForm.hidden = true
        editPriceBtn.setAttribute('aria-expanded', 'false')
        editPriceBtn.focus({ preventScroll: true })
      }
      pfCancel.addEventListener('click', closePrice)
      priceForm.addEventListener('keydown', event => {
        if (event.key !== 'Escape' || event.isComposing) return
        event.preventDefault()
        event.stopPropagation()
        closePrice()
      })
      priceForm.addEventListener('submit', async event => {
        event.preventDefault()
        const rawPrice = priceInput.value.trim()
        if (!rawPrice) return
        pfSubmit.disabled = true
        setFeedback(pfFeedback, text.saving)
        try {
          const updatedDish = await apiRequest('./api/dishes/price', {
            method: 'POST',
            body: { dish_id: dish.id, price: rawPrice },
          })
          Object.assign(dish, updatedDish)
          priceInput.value = ''
          priceForm.hidden = true
          renderDishes()
        } catch (err) {
          setFeedback(pfFeedback, errorMessage(err, text.rateUnavailable), 'error')
        } finally {
          pfSubmit.disabled = false
        }
      })
    }
    subview.append(priceBar)
    if (priceForm) subview.append(priceForm)

    if (canRate) {
      const dishRateSlot = document.createElement('div')
      dishRateSlot.className = 'rate-slot'
      subview.append(dishRateSlot)
      const initialFb = dishFeedbackFlash.dishID === dish.id ? dishFeedbackFlash : null
      createRater({
        container: dishRateSlot,
        title: text.rateDish,
        savedScore: dish.my_score || 0,
        initialFeedback: initialFb,
        deletable: !dish.mine,
        onSave: async nextScore => {
          const updated = await apiRequest('./api/rate', {
            method: 'POST',
            body: { dish_id: dish.id, score: nextScore },
          })
          if (Number.isInteger(updated?.score)) dish.score = updated.score
          if (Number.isInteger(updated?.count)) dish.count = updated.count
          dish.my_score = Number.isInteger(updated?.my_score) ? updated.my_score : nextScore
          dishFeedbackFlash = { dishID: dish.id, msg: text.ratingSaved, state: 'saved' }
          await refreshPlaceDetail(chosen.id, { preserveDish: dish.id })
          return updated
        },
        onDelete: async () => {
          const updated = await apiRequest('./api/rate', {
            method: 'DELETE',
            search: { dish_id: String(dish.id) },
          })
          if (Number.isInteger(updated?.score)) dish.score = updated.score
          if (Number.isInteger(updated?.count)) dish.count = updated.count
          dish.my_score = 0
          dishFeedbackFlash = { dishID: dish.id, msg: text.ratingDeleted, state: 'saved' }
          await refreshPlaceDetail(chosen.id, { preserveDish: dish.id })
          return updated
        },
      })
    }

    const dishReviewsSlot = document.createElement('div')
    dishReviewsSlot.className = 'subpanel'
    subview.append(dishReviewsSlot)
    renderReviewsBlock({
      container: dishReviewsSlot,
      reviews: dish.reviews,
      canRate,
      hasScore: (dish.my_score || 0) > 0,
      photoTarget: { dishId: dish.id },
      onPhoto: reviews => {
        dish.reviews = reviews
        renderDishes()
      },
      onSubmit: async reviewText => {
        const resp = await apiRequest('./api/review', {
          method: 'POST',
          body: { dish_id: dish.id, text: reviewText },
        })
        if (Array.isArray(resp?.reviews)) dish.reviews = resp.reviews
        dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
        renderDishes()
      },
      onDelete: async () => {
        const resp = await apiRequest('./api/review', {
          method: 'DELETE',
          search: { dish_id: String(dish.id) },
        })
        if (Array.isArray(resp?.reviews)) dish.reviews = resp.reviews
        renderDishes()
      },
      onClearPhoto: async () => {
        const resp = await apiRequest('./api/review', {
          method: 'POST',
          body: { dish_id: dish.id, clear_photo: true },
        })
        if (Array.isArray(resp?.reviews)) dish.reviews = resp.reviews
        renderDishes()
      },
    })
  }

  function renderDishes() {
    const ul = $('dishes-list')
    const empty = $('dishes-empty')
    const listView = $('dishes-list-view')
    const subview = $('dish-subview')
    ul.textContent = ''
    const dishes = Array.isArray(chosenDetail?.dishes) ? chosenDetail.dishes : []
    $('tab-dishes').textContent = dishes.length
      ? text.tabDishes + ' (' + countFmt.format(dishes.length) + ')'
      : text.tabDishes
    $('dishes-title').textContent = dishes.length
      ? text.dishesTitle + ' (' + countFmt.format(dishes.length) + ')'
      : text.dishesTitle
    empty.textContent = text.dishesEmpty
    empty.hidden = dishes.length > 0
    const feedback = $('dishes-feedback')
    feedback.hidden = !dishFeedbackFlash.msg || dishFeedbackFlash.dishID > 0
    if (!feedback.hidden) setFeedback(feedback, dishFeedbackFlash.msg, dishFeedbackFlash.state)
    const canRate = canInteract
    $('toggle-add-dish').hidden = !canRate

    const activeDish = activeDishID ? dishes.find(d => d.id === activeDishID) : null
    if (activeDish) {
      listView.hidden = true
      showAddDishForm(false)
      subview.hidden = false
      syncTelegramBackButton()
      renderDishSubview(activeDish, canRate)
      return
    }

    activeDishID = 0
    subview.hidden = true
    subview.textContent = ''
    listView.hidden = false
    syncTelegramBackButton()

    for (const dish of dishes) {
      const li = document.createElement('li')
      li.className = 'dish-card'

      const rowBtn = document.createElement('button')
      rowBtn.type = 'button'
      rowBtn.className = 'dish-row'
      const main = document.createElement('div')
      main.className = 'dish-row-main'
      const nameEl = document.createElement('div')
      nameEl.className = 'dish-name'
      nameEl.textContent = dish.name
      const subEl = document.createElement('div')
      subEl.className = 'dish-sub'
      const subParts = []
      if (dish.price) subParts.push(dish.price)
      const dRate = rating(dish)
      subParts.push(dRate ? dRate + ' (' + countFmt.format(dish.count) + ')' : text.unrated)
      if (dish.my_score > 0) subParts.push(text.myRatingCompact.replace('{score}', scoreFmt.format(dish.my_score / 10)))
      subEl.textContent = subParts.join(' · ')
      main.append(nameEl, subEl)

      const chevron = document.createElement('span')
      chevron.className = 'dish-chevron'
      chevron.setAttribute('aria-hidden', 'true')
      chevron.textContent = '›'
      rowBtn.append(main, chevron)
      rowBtn.addEventListener('click', () => {
        dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
        activeDishID = dish.id
        renderDishes()
      })
      li.append(rowBtn)
      ul.append(li)
    }
  }

  function renderSelectedCard(focus = false) {
    const place = chosen
    if (!place || (!singlePlaceID && viewMode !== 'place')) return
    const pinned = hasCoordinates(place)
    for (const [id, ref] of placeRefs) {
      const active = String(id === place.id)
      ref.listButton.setAttribute('aria-pressed', active)
      if (ref.pin) ref.pin.setAttribute('aria-pressed', active)
    }
    $('selected').hidden = false
    $('place-name').textContent = placeName(place)
    $('place-address').textContent = place.address || ''
    $('place-address').hidden = !place.address
    updateBookmarkButton(place)

    const scoreDisplay = rating(place)
    const values = [scoreDisplay ? scoreDisplay + ' (' + countFmt.format(place.count) + ')' : text.unrated]
    if (pinned && Number.isFinite(place.distance_m)) values.push(formatDistance(place.distance_m) + ' ' + text.straight)
    $('place-stats').textContent = values.join(' · ')

    const pioneerName = chosenDetail?.pioneer_name || ''
    $('place-pioneer').textContent = pioneerName ? text.pioneer.replace('{name}', pioneerName) : ''
    $('place-pioneer').hidden = !pioneerName

    const notes = []
    if (place.uncertain) notes.push(text.uncertain)
    if (!pinned) notes.push(text.noPinNote)
    $('place-status').hidden = !notes.length
    $('place-status').textContent = notes.join(' · ')

    const canRate = canInteract
    const rateSlot = $('place-rate-slot')
    rateSlot.hidden = !canRate
    if (canRate) {
      if (placeRaterPlaceID !== place.id || !placeRaterCtrl || !rateSlot.firstChild) {
        placeRaterPlaceID = place.id
        placeRaterCtrl = createRater({
          container: rateSlot,
          title: text.ratePlace,
          savedScore: place.my_score || 0,
          onSave: async nextScore => {
            const updated = await apiRequest('./api/rate', {
              method: 'POST',
              body: { place_id: place.id, score: nextScore },
            })
            syncPlaceInCatalog({ ...updated, id: place.id })
            await refreshPlaceDetail(place.id)
            return updated
          },
          onDelete: async () => {
            const updated = await apiRequest('./api/rate', {
              method: 'DELETE',
              search: { place_id: String(place.id) },
            })
            syncPlaceInCatalog({ ...updated, id: place.id, my_score: 0 })
            await refreshPlaceDetail(place.id)
            return updated
          },
        })
      } else {
        placeRaterCtrl.syncSaved(place.my_score || 0)
      }
    } else {
      placeRaterPlaceID = 0
      placeRaterCtrl = null
      rateSlot.textContent = ''
    }

    const { googleHref, yandexHref } = externalMapURLs(place, chosenDetail)
    $('google-link').href = googleHref
    $('yandex-link').href = yandexHref

    const canEdit = Boolean(chosenDetail?.can_edit)
    const canDelete = Boolean(chosenDetail?.can_delete)
    let togglePlaceEdit = () => {}

    const manageActions = $('place-manage-actions')
    manageActions.textContent = ''
    manageActions.hidden = !canEdit
    if (canEdit) {
      const manageBtn = document.createElement('button')
      manageBtn.type = 'button'
      manageBtn.className = 'btn-ghost place-manage-btn'
      manageBtn.textContent = text.editPlace
      manageBtn.addEventListener('click', () => togglePlaceEdit())
      manageActions.append(manageBtn)
    }

    renderReviewsBlock({
      container: $('place-reviews-slot'),
      reviews: chosenDetail?.reviews || [],
      canRate,
      hasScore: (place.my_score || 0) > 0,
      photoTarget: { placeId: place.id },
      onPhoto: reviews => {
        if (chosenDetail) chosenDetail.reviews = reviews
        renderSelectedCard()
      },
      onSubmit: async reviewText => {
        const resp = await apiRequest('./api/review', {
          method: 'POST',
          body: { place_id: place.id, text: reviewText },
        })
        if (chosenDetail && Array.isArray(resp?.reviews)) chosenDetail.reviews = resp.reviews
        renderSelectedCard()
      },
      onDelete: async () => {
        const resp = await apiRequest('./api/review', {
          method: 'DELETE',
          search: { place_id: String(place.id) },
        })
        if (chosenDetail && Array.isArray(resp?.reviews)) chosenDetail.reviews = resp.reviews
        renderSelectedCard()
      },
      onClearPhoto: async () => {
        const resp = await apiRequest('./api/review', {
          method: 'POST',
          body: { place_id: place.id, clear_photo: true },
        })
        if (chosenDetail && Array.isArray(resp?.reviews)) chosenDetail.reviews = resp.reviews
        renderSelectedCard()
      },
    })

    const editActions = $('place-edit-actions')
    editActions.textContent = ''
    editActions.hidden = true
    if (canEdit) {
      const form = document.createElement('form')
      form.className = 'inline-form'
      form.hidden = true
      const nameInput = document.createElement('input')
      nameInput.type = 'text'
      nameInput.maxLength = 120
      nameInput.value = place.name || ''
      nameInput.placeholder = 'Название'
      const addrInput = document.createElement('input')
      addrInput.type = 'text'
      addrInput.maxLength = 200
      addrInput.value = place.address || ''
      addrInput.placeholder = 'Адрес'
      const latInput = document.createElement('input')
      latInput.type = 'text'
      latInput.inputMode = 'decimal'
      latInput.value = place.lat != null ? String(place.lat) : ''
      latInput.placeholder = 'Широта'
      const lonInput = document.createElement('input')
      lonInput.type = 'text'
      lonInput.inputMode = 'decimal'
      lonInput.value = place.lon != null ? String(place.lon) : ''
      lonInput.placeholder = 'Долгота'
      const submitBtn = document.createElement('button')
      submitBtn.type = 'submit'
      submitBtn.className = 'btn-save form-action'
      submitBtn.textContent = text.saveScore
      const cancelBtn = document.createElement('button')
      cancelBtn.type = 'button'
      cancelBtn.className = 'btn-ghost form-action'
      cancelBtn.textContent = text.cancel
      const actions = document.createElement('div')
      actions.className = 'inline-form-actions form-actions'
      actions.append(submitBtn, cancelBtn)
      if (canDelete) {
        const delBtn = document.createElement('button')
        delBtn.type = 'button'
        delBtn.className = 'btn-ghost btn-delete-inline place-form-delete'
        delBtn.title = text.deletePlace
        delBtn.setAttribute('aria-label', text.deletePlace)
        delBtn.append(trashIcon(14))
        delBtn.addEventListener('click', async () => {
          const app = telegram()
          const ok = app?.showConfirm ? await new Promise(resolve => app.showConfirm(text.deletePlace + '?', resolve)) : confirm(text.deletePlace + '?')
          if (!ok) return
          delBtn.disabled = true
          try {
            await apiRequest('./api/place', { method: 'DELETE', search: { place_id: String(place.id) } })
            form.hidden = true
            editActions.hidden = true
            if (singlePlaceID) {
              setStatus(text.placeDeleted)
            } else {
              openOverview()
              await loadPlaces()
            }
          } catch (err) {
            delBtn.disabled = false
          }
        })
        actions.append(delBtn)
      }
      const feedback = document.createElement('p')
      feedback.className = 'form-feedback'
      feedback.setAttribute('role', 'status')
      form.append(nameInput, addrInput, latInput, lonInput, actions, feedback)
      togglePlaceEdit = () => {
        const open = editActions.hidden
        editActions.hidden = !open
        form.hidden = !open
        if (open) form.scrollIntoView({ block: 'nearest' })
      }
      cancelBtn.addEventListener('click', () => {
        form.hidden = true
        editActions.hidden = true
      })
      form.addEventListener('submit', async event => {
        event.preventDefault()
        submitBtn.disabled = true
        setFeedback(feedback, text.saving)
        try {
          const body = { place_id: place.id }
          const name = nameInput.value.trim()
          if (name) body.name = name
          const addr = addrInput.value.trim()
          if (addr) body.address = addr
          const lat = parseFloat(latInput.value)
          const lon = parseFloat(lonInput.value)
          if (Number.isFinite(lat) && Number.isFinite(lon)) {
            body.lat = lat
            body.lon = lon
          }
          const resp = await apiRequest('./api/place/edit', { method: 'POST', body })
          if (resp?.place) syncPlaceInCatalog(resp.place)
          await refreshPlaceDetail(place.id)
          form.hidden = true
          editActions.hidden = true
          setFeedback(feedback, text.ratingSaved, 'saved')
        } catch (err) {
          setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
        } finally {
          submitBtn.disabled = false
        }
      })
      editActions.append(form)
    }

    renderDishes()
    if (focus) $('place-name').focus({ preventScroll: false })
  }

  async function refreshPlaceDetail(placeID, { preserveDish = activeDishID } = {}) {
    const seq = ++detailSeq
    try {
      const data = await apiRequest('./api/place', { search: { id: String(placeID) } })
      if (seq !== detailSeq || chosen?.id !== placeID) return
      chosenDetail = data
      activeDishID = preserveDish && Array.isArray(data?.dishes) && data.dishes.some(d => d.id === preserveDish)
        ? preserveDish
        : 0
      if (activeDishID > 0 && initialDishID === activeDishID) setActiveTab('dishes')
      if (data?.place) syncPlaceInCatalog(data.place)
      renderSelectedCard()
    } catch {}
  }

  function select(place, focus = false) {
    const changed = chosen?.id !== place.id
    if (!singlePlaceID && viewMode === 'overview') {
      savedScrollY = window.scrollY || 0
    }
    viewMode = 'place'
    chosen = place
    if (changed) {
      chosenDetail = null
      activeDishID = initialDishID && singlePlaceID === place.id ? initialDishID : 0
      activeTab = activeDishID > 0 ? 'dishes' : 'overview'
      showAddDishForm(false)
    }
    $('overview').hidden = !singlePlaceID
    setActiveTab(activeTab)
    renderSelectedCard(focus)
    syncTelegramBackButton()
    if (!singlePlaceID) window.scrollTo(0, 0)
    if (changed) refreshPlaceDetail(place.id, { preserveDish: activeDishID })
  }

  $('save-place').addEventListener('click', async () => {
    if (!chosen || !canInteract) return
    const btn = $('save-place')
    btn.disabled = true
    try {
      const resp = await apiRequest('./api/place/save', {
        method: 'POST',
        body: { place_id: chosen.id },
      })
      if (!chosenDetail) chosenDetail = {}
      const saved = Boolean(resp?.saved)
      chosenDetail.saved = saved
      syncPlaceInCatalog({ id: chosen.id, saved })
      haptic()
      updateBookmarkButton(chosen)
      refreshPlaceDetail(chosen.id)
    } catch {} finally {
      btn.disabled = false
    }
  })

  function showAddDishForm(open, restoreFocus = false) {
    $('add-dish-form').hidden = !open
    const toggle = $('toggle-add-dish')
    toggle.setAttribute('aria-expanded', String(open))
    if (open) {
      setFeedback($('add-dish-feedback'), '')
      $('dish-name-input').focus()
    } else if (restoreFocus) toggle.focus({ preventScroll: true })
  }

  $('toggle-add-dish').addEventListener('click', () => showAddDishForm($('add-dish-form').hidden))
  $('dish-add-cancel').addEventListener('click', () => showAddDishForm(false, true))
  $('add-dish-form').addEventListener('keydown', event => {
    if (event.key !== 'Escape' || event.isComposing) return
    event.preventDefault()
    event.stopPropagation()
    showAddDishForm(false, true)
  })

  $('add-dish-form').addEventListener('submit', async event => {
    event.preventDefault()
    const placeID = chosen?.id
    if (!placeID) return
    const name = $('dish-name-input').value.trim()
    const price = $('dish-price-input').value.trim()
    const feedback = $('add-dish-feedback')
    if (!name) {
      setFeedback(feedback, text.rateInvalid, 'error')
      $('dish-name-input').focus()
      return
    }
    const submitBtn = $('dish-add-submit')
    if (submitBtn.disabled) return
    submitBtn.disabled = true
    setFeedback(feedback, text.saving)
    try {
      const resp = await apiRequest('./api/dishes', {
        method: 'POST',
        body: { place_id: placeID, name, price },
      })
      if (chosen?.id !== placeID) return
      if (!chosenDetail) chosenDetail = {}
      if (Array.isArray(resp?.dishes)) chosenDetail.dishes = resp.dishes
      activeDishID = Number.isInteger(resp?.dish_id) ? resp.dish_id : 0
      $('dish-name-input').value = ''
      $('dish-price-input').value = ''
      showAddDishForm(false)
      renderDishes()
      if (workspaceView === 'nearby' && viewMode === 'place' && activeTab === 'dishes') {
        const focusTarget = $('dish-subview').querySelector('.dish-subview-title') || $('toggle-add-dish')
        focusTarget.focus()
      }
      showFeedbackSticker('./dish-added.webp')
    } catch (err) {
      if (chosen?.id === placeID) setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
    } finally {
      submitBtn.disabled = false
    }
  })

  for (const id of ['google-link', 'yandex-link']) {
    $(id).addEventListener('click', event => {
      const app = telegram()
      if (!$(id).href || !app?.initData || typeof app.openLink !== 'function') return
      app.openLink($(id).href)
      event.preventDefault()
    })
  }

  function appendListItem(container, place, pinned) {
    const li = document.createElement('li')
    const button = document.createElement('button')
    const main = document.createElement('span')
    const name = document.createElement('span')
    const range = document.createElement('span')
    const saved = Boolean(place.saved)
    const rated = (place.my_score || 0) > 0
    if (rated && !saved) button.classList.add('row-rated')
    else if (saved && rated) button.classList.add('row-saved')
    else if (saved && !rated) button.classList.add('row-want')
    button.type = 'button'
    main.className = 'list-main'
    name.className = 'list-name'
    name.textContent = place.name
    main.append(name)
    if (lang !== 'ka' && place.en_name) {
      const alias = document.createElement('span')
      alias.className = 'list-sub'
      alias.textContent = place.en_name
      main.append(alias)
    } else if (!pinned && place.address) {
      const sub = document.createElement('span')
      sub.className = 'list-sub'
      sub.textContent = place.address
      main.append(sub)
    }
    range.className = 'range'
    renderRange(range, place, pinned)
    button.append(main, range)
    button.addEventListener('click', () => {
      select(place, true)
      if (pinned && map && !map.getBounds().contains([place.lon, place.lat])) map.jumpTo({ center: [place.lon, place.lat] })
    })
    placeRefs.set(place.id, { listButton: button, listRange: range, pin: null })
    li.append(button)
    container.append(li)
  }

  function matchesSearch(place) {
    if (!searchTokens.length) return true
    const entry = searchIndex.get(place.id)
    if (!entry) return false
    return searchTokens.every(alts => alts.some(tok => entry.joined.includes(tok)))
  }

  function placePassesViewFilter(place) {
    const saved = Boolean(place.saved)
    const rated = (place.my_score || 0) > 0
    if (filterMode === 'want') return saved && !rated
    if (filterMode === 'fav') return saved && rated
    if (filterMode === 'saved') return saved
    if (filterMode === 'rated') return rated
    return true
  }
  function applyFilter() {
    const shown = place => !(hideUncertain && place.uncertain) && matchesSearch(place) && placePassesViewFilter(place)
    for (const place of pinnedPlaces.concat(unpinnedPlaces)) {
      const ref = placeRefs.get(place.id)
      if (!ref) continue
      const hidden = !shown(place)
      ref.listButton.closest('li').hidden = hidden
      if (ref.pin) ref.pin.hidden = hidden
    }
    const pinnedCount = pinnedPlaces.filter(shown).length
    const unpinnedCount = unpinnedPlaces.filter(shown).length
    $('pinned-list').hidden = !pinnedCount
    $('unpinned').hidden = !unpinnedCount
    searchEmpty.hidden = !(searchTokens.length > 0 && pinnedCount === 0 && unpinnedCount === 0)
    filter.hidden = !hideUncertain && !pinnedPlaces.concat(unpinnedPlaces).some(place => place.uncertain)
    filter.setAttribute('aria-pressed', String(hideUncertain))
    syncControlsRow()
    if (chosen && !shown(chosen)) {
      chosen = null
    }
  }

  function renderFilterChips() {
    const legend = $('map-legend')
    if (!legend) return
    $('legend-title-text').textContent = text.legendTitle
    const labels = {
      all: text.filterAll,
      rated: text.filterRated,
      want: text.filterWant,
      fav: text.filterFav,
    }
    for (const btn of legend.querySelectorAll('[data-filter]')) {
      const mode = btn.dataset.filter
      btn.textContent = labels[mode]
      btn.classList.toggle('is-active', filterMode === mode)
      btn.setAttribute('aria-pressed', String(filterMode === mode))
      btn.onclick = () => {
        filterMode = mode
        haptic('selection')
        renderFilterChips()
        applyFilter()
      }
    }
    legend.hidden = false
  }

  function nextFrame(fn) {
    return typeof requestAnimationFrame === 'function' ? requestAnimationFrame(fn) : setTimeout(fn, 0)
  }

  function cancelFrame(id) {
    if (!id) return
    if (typeof cancelAnimationFrame === 'function') cancelAnimationFrame(id)
    else clearTimeout(id)
  }

  function scheduleSearchFilter(immediate = false) {
    clearTimeout(searchTimer)
    searchTimer = 0
    cancelFrame(searchRaf)
    searchRaf = 0
    const run = () => {
      searchRaf = 0
      applyFilter()
    }
    if (immediate) {
      searchRaf = nextFrame(run)
      return
    }
    searchTimer = setTimeout(() => {
      searchTimer = 0
      searchRaf = nextFrame(run)
    }, 50)
  }

  function clearSearch(refocus = false) {
    clearTimeout(searchTimer)
    searchTimer = 0
    cancelFrame(searchRaf)
    searchRaf = 0
    searchQuery = ''
    searchTokens = []
    searchInput.value = ''
    searchClear.hidden = true
    applyFilter()
    if (refocus) searchInput.focus()
  }

  searchInput.addEventListener('input', () => {
    searchQuery = searchInput.value
    searchClear.hidden = !searchQuery
    searchTokens = parseSearchTokens(searchQuery)
    scheduleSearchFilter(!searchQuery.trim())
  })

  searchInput.addEventListener('keydown', event => {
    if (event.key === 'Enter') {
      event.preventDefault()
      searchInput.blur()
    } else if (event.key === 'Escape' && searchInput.value) {
      event.preventDefault()
      clearSearch(false)
    }
  })

  searchClear.addEventListener('click', () => clearSearch(true))
  searchReset.addEventListener('click', () => clearSearch(true))

  function sortContainer(container, places) {
    const sorted = [...places].sort(comparators[sortMode])
    for (const place of sorted) {
      const li = placeRefs.get(place.id)?.listButton.closest('li')
      if (li) container.append(li)
    }
  }

  const hasDistances = () => pinnedPlaces.some(place => Number.isFinite(place.distance_m))
  const canLocateForSort = () => canInteract && pinnedPlaces.length > 0 && viewParam !== 'saved'

  function sortList() {
    sortSelect.value = sortMode
    sortOptions.get('distance').disabled = !hasDistances() && !canLocateForSort()
    sortContainer($('pinned-list'), pinnedPlaces)
    sortContainer($('unpinned-list'), unpinnedPlaces)
  }

  sortSelect.addEventListener('change', async () => {
    const mode = sortSelect.value
    if (!sortOptions.has(mode)) return
    sortStatus.textContent = ''
    haptic('selection')
    if (mode !== 'distance' || hasDistances()) {
      sortMode = mode
      sortList()
      return
    }
    if (!canLocateForSort()) {
      sortSelect.value = sortMode
      return
    }
    const request = catalogRequest
    const current = () => request === catalogRequest && workspaceView === 'nearby' && viewMode === 'overview'
    sortStatus.textContent = text.sortLocationIntro
    sortSelect.disabled = true
    try {
      await new Promise(resolve => nextFrame(() => nextFrame(resolve)))
      if (!current()) return
      const coords = await requestUserLocation()
      if (!current()) return
      if (!coords) {
        sortStatus.textContent = text.sortLocationDenied
        return
      }
      sortMode = mode
      applyUserLocation(coords)
    } finally {
      if (sortStatus.textContent === text.sortLocationIntro) sortStatus.textContent = ''
      sortSelect.disabled = false
      sortSelect.value = sortMode
    }
  })

  filter.addEventListener('click', () => {
    hideUncertain = !hideUncertain
    haptic('selection')
    applyFilter()
  })

  function visibleList(pinned, unpinned) {
    const pinnedItems = $('pinned-list')
    const unpinnedBox = $('unpinned')
    const unpinnedItems = $('unpinned-list')
    pinnedItems.hidden = !pinned.length
    for (const place of pinned) appendListItem(pinnedItems, place, true)
    unpinnedBox.hidden = !unpinned.length
    if (unpinned.length) {
      $('unpinned-title').textContent = text.unpinnedHeading
      for (const place of unpinned) appendListItem(unpinnedItems, place, false)
    }
  }

  function loadResource(node) {
    return new Promise((resolve, reject) => {
      node.crossOrigin = 'anonymous'
      node.addEventListener('load', resolve, { once: true })
      node.addEventListener('error', reject, { once: true })
      document.head.append(node)
    })
  }

  let mapLibrary

  function loadMapLibrary() {
    if (!mapLibrary) {
      const base = 'https://cdn.jsdelivr.net/npm/maplibre-gl@5.24.1/dist/'
      const script = document.createElement('script')
      script.src = base + 'maplibre-gl.js'
      script.integrity = 'sha384-nXMl9YiLoSG5KBPTFgvxVuIqQQcqIvo0bFrvoEaGJC6r7IibIzF1S36Zbf/sKBtL'
      const css = document.createElement('link')
      css.rel = 'stylesheet'
      css.href = base + 'maplibre-gl.css'
      css.integrity = 'sha384-uTttxo/aOKbdE5RlD/SPzSDoDmNvGlUYPjONi2MN/b7c9HPSvW07OIuyP7uL6jxK'
      mapLibrary = Promise.all([loadResource(script), loadResource(css)])
        .then(() => window.maplibregl)
        .catch(error => {
          script.remove()
          css.remove()
          mapLibrary = null
          throw error
        })
    }
    return mapLibrary
  }

  function mapStyle() {
    const theme = document.documentElement.dataset.theme
    const dark = theme === 'dark' || (!theme && matchMedia('(prefers-color-scheme: dark)').matches)
    return 'https://tiles.openfreemap.org/styles/' + (dark ? 'dark' : 'positron')
  }

  function cityMapFrame(gl, places) {
    const points = places.filter(({ lat, lon }) => coordinate(lat, lon))
    if (!points.length) return null
    const median = key => {
      const values = points.map(point => point[key]).sort((a, b) => a - b)
      const middle = Math.floor(values.length / 2)
      return (values[middle] + values[Math.floor((values.length - 1) / 2)]) / 2
    }
    const center = [median('lon'), median('lat')]
    const ranked = points.map(({ lat, lon }) => ({
      lat, lon, distance: distanceMetres(center[1], center[0], lat, lon),
    })).sort((a, b) => a.distance - b.distance)
    const radius = Math.max(12000, ranked[Math.floor((ranked.length - 1) * .9)].distance * 1.6)
    const bounds = new gl.LngLatBounds()
    for (const { lat, lon, distance } of ranked) {
      if (distance <= radius) bounds.extend([lon, lat])
    }
    const zoom = 10.25
    return {
      options: { center, zoom },
      fit(map) {
        const { clientWidth, clientHeight } = map.getContainer()
        const padding = Math.min(32, Math.floor(Math.min(clientWidth, clientHeight) * .1))
        const camera = map.cameraForBounds(bounds, { padding, maxZoom: 13 })
        if (camera?.zoom >= zoom) map.jumpTo(camera)
      },
    }
  }

  function fitNearbyBounds() {
    if (!map || !isNearbyView || nearbyBoundsFitted || !userCoords) return
    nearbyBoundsFitted = true
    map.jumpTo({ center: [userCoords.longitude, userCoords.latitude], zoom: nearbyZoom })
  }

  const locateZoom = 15

  function locateIcon() {
    const icon = svgEl('svg', {
      width: 18,
      height: 18,
      viewBox: '0 0 14 14',
      'aria-hidden': 'true',
      fill: 'currentColor',
    })
    icon.append(svgEl('path', { d: 'M1.315 6.73c-.482.227-.39.94.134 1.037l4.06.724.723 4.06c.098.525.81.617 1.037.135l4.675-9.9a.55.55 0 0 0-.732-.73l-9.9 4.674h.002z' }))
    return icon
  }

  function createLocateControl(onLocate = locateCurrentPosition) {
    return {
      onAdd() {
        const container = document.createElement('div')
        container.className = 'maplibregl-ctrl maplibregl-ctrl-group map-locate-control'
        const button = document.createElement('button')
        button.type = 'button'
        button.className = 'map-locate'
        button.title = text.myLocation
        button.setAttribute('aria-label', text.myLocation)
        button.append(locateIcon())
        button.addEventListener('click', () => onLocate(button))
        container.append(button)
        return container
      },
      onRemove() {},
    }
  }

  async function locateCurrentPosition() {
    if (locateBusy || !map) return
    locateBusy = true
    const button = map.getContainer().querySelector('.map-locate')
    button?.classList.add('is-busy')
    button?.setAttribute('aria-busy', 'true')
    haptic('selection')
    try {
      if (!isNearbyView && !singlePlaceID) {
        await switchToCurrentLocation()
        return
      }
      const currentMap = map
      const fresh = await requestUserLocation()
      if (currentMap !== map || cityRefreshPending || workspaceView !== 'nearby') return
      const value = fresh || userCoords
      if (!value || !map) {
        setStatus(text.locationDenied)
        return
      }
      userCoords = value
      if (status.textContent === text.locationDenied) setStatus('')
      showPosition()
      map.easeTo({
        center: [value.longitude, value.latitude],
        zoom: Math.max(map.getZoom(), locateZoom),
        duration: 600,
      })
    } finally {
      locateBusy = false
      button?.classList.remove('is-busy')
      button?.removeAttribute('aria-busy')
    }
  }
  function addMapAttribution(gl, activeMap) {
    activeMap.addControl(new gl.AttributionControl({ compact: true }), 'top-left')
    const mapEl = activeMap.getContainer()
    let attribExpanded = false
    const syncAttribution = () => {
      const attrib = mapEl.querySelector('.maplibregl-ctrl-attrib')
      if (!attrib) return
      attrib.classList.toggle('maplibregl-compact-show', attribExpanded)
      attrib.querySelector('.maplibregl-ctrl-attrib-button')?.setAttribute('aria-expanded', String(attribExpanded))
      mapEl.classList.toggle('attrib-collapsed', !attribExpanded)
    }
    const toggle = event => {
      if (!event.target.closest('.maplibregl-ctrl-attrib-button')) return
      attribExpanded = !attribExpanded
      syncAttribution()
    }
    const onKey = event => {
      if ((event.key !== 'Enter' && event.key !== ' ') || !event.target.closest('.maplibregl-ctrl-attrib-button')) return
      event.preventDefault()
      event.stopPropagation()
      if (!event.repeat) toggle(event)
    }
    const events = ['styledata', 'sourcedata', 'resize']
    for (const event of events) activeMap.on(event, syncAttribution)
    mapEl.addEventListener('click', toggle)
    mapEl.addEventListener('keydown', onKey, true)
    activeMap.once('remove', () => {
      for (const event of events) activeMap.off(event, syncAttribution)
      mapEl.removeEventListener('click', toggle)
      mapEl.removeEventListener('keydown', onKey, true)
      mapEl.classList.remove('attrib-collapsed')
    })
    syncAttribution()
  }

  async function loadMap(places) {
    let stopped = false
    let timer
    const stop = () => {
      stopped = true
      clearTimeout(timer)
    }
    cancelMap = stop
    const failMap = () => {
      if (stopped) return
      stop()
      map?.remove()
      map = undefined
      stage.hidden = true
      setStatus(text.mapError)
    }
    timer = setTimeout(failMap, 12000)

    try {
      const gl = await loadMapLibrary()
      if (stopped) return
      stage.hidden = false
      const bounds = new gl.LngLatBounds()
      const nearbyPlaces = isNearbyView ? places.filter(place => Number.isFinite(place.distance_m)) : []
      const boundPlaces = nearbyPlaces.length ? nearbyPlaces : places
      const frame = !isNearbyView && !singlePlaceID ? cityMapFrame(gl, places) : null
      nearbyBoundsFitted = false
      if (!frame) {
        for (const place of boundPlaces) bounds.extend([place.lon, place.lat])
      }
      map = new gl.Map({
        container: 'map',
        style: mapStyle(),
        ...((isNearbyView && userCoords) ? { center: [userCoords.longitude, userCoords.latitude], zoom: nearbyZoom }
          : frame?.options || { bounds, fitBoundsOptions: { padding: 56, maxZoom: 13 } }),
        dragRotate: false,
        pitchWithRotate: false,
        touchPitch: false,
        attributionControl: false,
      })
      frame?.fit(map)
      map.touchZoomRotate.disableRotation()
      map.addControl(createLocateControl(), 'bottom-right')
      map.addControl(new gl.NavigationControl({ showCompass: false }), 'bottom-right')
      for (const zoomBtn of map.getContainer().querySelectorAll('.maplibregl-ctrl-zoom-in, .maplibregl-ctrl-zoom-out')) {
        zoomBtn.addEventListener('click', () => haptic('selection'))
      }
      addMapAttribution(gl, map)
      map.on('webglcontextlost', failMap)

      for (const place of places) {
        const pin = document.createElement('button')
        pin.type = 'button'
        pin.className = 'pin'
        updatePin(pin, place)
        pin.addEventListener('click', () => select(place))
        const ref = placeRefs.get(place.id)
        if (ref) ref.pin = pin
        new gl.Marker({ element: pin }).setLngLat([place.lon, place.lat]).addTo(map)
      }
      if (chosen && viewMode === 'place') renderSelectedCard()
      if (!singlePlaceID) applyFilter()

      const showMap = event => {
        if (event.sourceId !== 'openmaptiles' || !event.coord) return
        map.off('sourcedata', showMap)
        clearTimeout(timer)
        stage.classList.add('ready')
        setStatus('')
        map.resize()
        showPosition()
      }
      map.on('sourcedata', showMap)
    } catch {
      failMap()
    }
  }

  function applyUserLocation(value) {
    if (!value || !coordinate(value.latitude, value.longitude)) return
    let updatedDistance = false
    for (const place of pinnedPlaces) {
      if (Number.isFinite(place.distance_m)) continue
      place.distance_m = distanceMetres(value.latitude, value.longitude, place.lat, place.lon)
      updatedDistance = true
      const ref = placeRefs.get(place.id)
      if (ref) renderRange(ref.listRange, place, true)
    }
    sortList()
    if (updatedDistance && chosen && viewMode === 'place' && hasCoordinates(chosen)) renderSelectedCard()
  }

  function waitTelegramReady() {
    if (telegram()) return Promise.resolve()
    const script = document.querySelector('script[src^="https://telegram.org/"]')
    if (!script) return Promise.resolve()
    return new Promise(resolve => {
      let settled = false
      const finish = () => {
        if (settled) return
        settled = true
        resolve()
      }
      script.addEventListener('load', finish, { once: true })
      script.addEventListener('error', finish, { once: true })
      setTimeout(finish, 1500)
    })
  }

  async function requestUserLocation() {
    await waitTelegramReady()
    return new Promise(resolve => {
      let settled = false
      const finish = value => {
        if (settled) return
        settled = true
        cacheNearbyLocation(null)
        if (value && coordinate(value.latitude, value.longitude)) {
          resolve({ latitude: value.latitude, longitude: value.longitude })
          return
        }
        resolve(null)
      }
      let browserStarted = false
      const fallbackBrowser = () => {
        if (settled || browserStarted) return
        browserStarted = true
        if (navigator.geolocation) {
          navigator.geolocation.getCurrentPosition(result => finish(result.coords), () => finish(null), { timeout: 8000, maximumAge: 60000 })
        } else {
          finish(null)
        }
      }
      const manager = telegram()?.LocationManager
      if (telegram()?.isVersionAtLeast?.('8.0') && manager) {
        let initDone = false
        const initTimer = setTimeout(() => {
          if (initDone) return
          initDone = true
          fallbackBrowser()
        }, 4500)
        try {
          manager.init(() => {
            if (initDone || settled) return
            initDone = true
            clearTimeout(initTimer)
            if (!manager.isLocationAvailable) {
              fallbackBrowser()
              return
            }
            if (manager.isAccessRequested && !manager.isAccessGranted) {
              finish(null)
              return
            }
            let locDone = false
            const locTimeoutMs = manager.isAccessGranted ? 4500 : 15000
            const locTimer = setTimeout(() => {
              if (locDone) return
              locDone = true
              finish(null)
            }, locTimeoutMs)
            manager.getLocation(value => {
              if (locDone) return
              locDone = true
              clearTimeout(locTimer)
              if (value && coordinate(value.latitude, value.longitude)) finish(value)
              else finish(null)
            })
          })
        } catch {
          if (!initDone) {
            initDone = true
            clearTimeout(initTimer)
            fallbackBrowser()
          }
        }
      } else {
        fallbackBrowser()
      }
    })
  }

  function requestUserLocationOnce() {
    if (!locationPromise) locationPromise = requestUserLocation()
    return locationPromise
  }

  function cacheNearbyLocation(location) {
    clearTimeout(knownLocationTimer)
    knownNearbyLocation = location
    if (location) knownLocationTimer = setTimeout(() => { knownNearbyLocation = null }, knownLocationTTL)
  }

  async function knownLocationForCity(city) {
    const known = knownNearbyLocation
    if (!known || !city?.id || city.name !== known.city || Date.now() - known.at >= knownLocationTTL) return null
    const manager = telegram()?.LocationManager
    if (manager?.isAccessRequested && !manager.isAccessGranted) return null
    try {
      if (manager?.isAccessGranted !== true) {
        const permission = await navigator.permissions?.query({ name: 'geolocation' })
        if (permission?.state !== 'granted') return null
      }
      const detail = await apiRequest('./api/place', { search: { id: String(known.nearestID) } })
      if (known !== knownNearbyLocation || Date.now() - known.at >= knownLocationTTL || detail.city_id !== city.id) return null
      if (manager?.isAccessRequested && !manager.isAccessGranted) return null
      return known.coords
    } catch { return null }
  }

  function showPosition() {
    const activeMap = map
    const done = value => {
      if (activeMap !== map || !map || !value || !coordinate(value.latitude, value.longitude)) return
      userCoords = value
      applyUserLocation(value)
      fitNearbyBounds()
      const point = [value.longitude, value.latitude]
      if (!position) {
        const element = document.createElement('div')
        element.className = 'position'
        element.title = text.here
        element.setAttribute('role', 'img')
        element.setAttribute('aria-label', text.here)
        position = new window.maplibregl.Marker({ element })
      }
      position.setLngLat(point).addTo(map)
    }
    if (userCoords) {
      done(userCoords)
      return
    }
    if (isNearbyView) requestUserLocationOnce().then(done)
  }

  async function bootSinglePlace(request) {
    setStatus(text.loading)
    try {
      const data = await apiRequest('./api/place', { search: { id: String(singlePlaceID) } })
      if (request !== catalogRequest) return
      const place = data?.place
      if (!place || !place.id) {
        setStatus(text.rateMissing)
        return
      }
      if (Number.isSafeInteger(data.city_id) && data.city_id > 0) singlePlaceCityID = data.city_id
      $('overview').hidden = false
      searchWrap.hidden = true
      $('list').hidden = true
      filter.hidden = true
      $('filter-chips').hidden = true
      $('map-legend').hidden = true
      syncControlsRow()
      if (typeof data.city === 'string' && data.city) {
        syncMapCity(data.city)
      }
      viewMode = 'place'
      chosen = place
      chosenDetail = data
      activeDishID = initialDishID && Array.isArray(data.dishes) && data.dishes.some(d => d.id === initialDishID)
        ? initialDishID
        : 0
      activeTab = activeDishID > 0 ? 'dishes' : 'overview'
      pinnedPlaces = hasCoordinates(place) ? [place] : []
      unpinnedPlaces = hasCoordinates(place) ? [] : [place]
      $('places').hidden = false
      setActiveTab(activeTab)
      renderSelectedCard()
      syncTelegramBackButton()
      if (hasCoordinates(place)) {
        setStatus(text.mapLoading)
        loadMap([place])
      } else {
        stage.hidden = true
        setStatus('')
      }
    } catch (err) {
      if (request === catalogRequest) setStatus(errorMessage(err, text.unavailable))
    }
  }

  function renderPlacesData(data) {
    const pinned = []
    const unpinned = []
    for (const place of Array.isArray(data.places) ? data.places : []) {
      if (!Number.isSafeInteger(place?.id) || place.id <= 0 || typeof place.name !== 'string' || !place.name.trim()) continue
      if (hasCoordinates(place)) pinned.push(place)
      else if (place.lat == null && place.lon == null) unpinned.push(place)
    }
    if (!pinned.length && !unpinned.length) {
      setStatus(text.empty)
      return
    }
    catalogCity = typeof data.city === 'string' ? data.city : ''
    syncMapCity(catalogCity)
    pinnedPlaces = pinned
    unpinnedPlaces = unpinned
    placeRefs.clear()
    searchIndex.clear()
    $('pinned-list').textContent = ''
    $('unpinned-list').textContent = ''
    for (const place of pinned.concat(unpinned)) {
      searchIndex.set(place.id, buildSearchEntry(place))
    }
    if (isNearbyView && userCoords) applyUserLocation(userCoords)
    if (sortMode === 'distance' && !hasDistances()) sortMode = 'matches'
    visibleList(pinned, unpinned)
    sortList()
    renderFilterChips()
    applyFilter()
    searchWrap.hidden = Boolean(singlePlaceID)
    syncControlsRow()
    sortSelect.hidden = Boolean(singlePlaceID)
    viewMode = 'overview'
    chosen = null
    chosenDetail = null
    $('overview').hidden = false
    $('selected').hidden = true
    $('places').hidden = false
    if (!pinned.length) {
      stage.hidden = true
      if (workspaceCity && !isNearbyView) showNearbyActions('')
      else setStatus('')
      return
    }
    setStatus(text.mapLoading)
    loadMap(pinned)
  }

  async function fetchDiscoverBatch() {
    const exclude = discoverShown.map(p => p.id).join(',')
    const search = { limit: String(discoverBatchSize) }
    if (exclude) search.exclude = exclude
    const data = await apiRequest('./api/discover', { search })
    if (!Array.isArray(data?.places)) throw new Error('invalid_discover_response')
    discoverPlaces = discoverPlaces.concat(data.places)
    discoverHasMore = data.places.length === discoverBatchSize
    discoverError = ''
  }

  function updateDiscoverCounts() {
    const node = $('discover-counts')
    if (!node) return
    node.textContent = text.discoverCounts.replace('{likes}', String(discoverLikes)).replace('{dislikes}', String(discoverDislikes))
    node.setAttribute('role', 'img')
    node.setAttribute('aria-label', text.rankLikes + ': ' + discoverLikes + ', ' + text.rankPasses + ': ' + discoverDislikes)
  }

  function renderDiscoverSwipeHint() {
    const hint = document.createElement('div')
    hint.className = 'discover-swipe-hint'
    const caption = document.createElement('p')
    caption.className = 'swipe-caption'
    caption.textContent = text.swipeCaption
    const directions = document.createElement('div')
    directions.className = 'swipe-directions'
    for (const [label, description] of [[text.discoverPass, text.swipeLeft], [text.discoverLike, text.swipeRight]]) {
      const direction = document.createElement('span')
      direction.setAttribute('role', 'img')
      direction.setAttribute('aria-label', description)
      const icon = svgEl('svg', { viewBox: '0 0 28 24', 'aria-hidden': 'true' })
      icon.append(svgEl('path', { d: 'M25 19C23 11 15 7 5 10m5-6-5 6 7 4' }))
      const name = document.createElement('span')
      name.textContent = label
      direction.append(icon, name)
      directions.append(direction)
    }
    hint.append(caption, directions)
    return hint
  }

  function renderDiscoverCard(place, level) {
    const card = document.createElement('div')
    card.className = 'discover-card'
    card.style.zIndex = String(10 - level)
    const scale = 1 - level * 0.05
    card.style.transform = 'scale(' + scale + ') translateY(' + (level * 8) + 'px)'
    const title = document.createElement('h3')
    title.textContent = placeName(place)
    const stats = document.createElement('p')
    stats.className = 'discover-stats'
    stats.textContent = rating(place) || text.unrated
    const addr = document.createElement('p')
    addr.className = 'discover-addr'
    addr.textContent = place.address || ''
    const details = document.createElement('div')
    details.className = 'discover-place'
    details.append(title, stats, addr)
    const likeStamp = document.createElement('span')
    likeStamp.className = 'discover-stamp discover-stamp-like'
    likeStamp.textContent = '❤️ ' + text.discoverLike
    const nopeStamp = document.createElement('span')
    nopeStamp.className = 'discover-stamp discover-stamp-nope'
    nopeStamp.textContent = '✖️ ' + text.discoverPass
    card.append(details)
    if (level === 0 && !discoverSwipeLearned) card.append(renderDiscoverSwipeHint())
    card.append(likeStamp, nopeStamp)
    return card
  }

  function preloadDiscoverAnimation() {
    if (!discoverAnimation) {
      const image = new Image()
      image.src = './match-cat-loop.webp'
      discoverAnimation = image.decode().then(() => true, () => false)
    }
    return discoverAnimation
  }

  async function syncDiscoverAnimation() {
    const cat = $('discover-deck').querySelector('.discover-cat')
    if (!cat) return
    const still = () => document.hidden || $('discover-view').hidden
      || window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (still() || !cat.getAttribute('src')) cat.setAttribute('src', './match-cat.webp')
    if (!still() && await preloadDiscoverAnimation() && !still()) {
      if (cat.getAttribute('src') !== './match-cat-loop.webp') cat.setAttribute('src', './match-cat-loop.webp')
    }
  }

  document.addEventListener('visibilitychange', syncDiscoverAnimation)

  function markDiscoverSwipeLearned() {
    if (discoverSwipeLearned) return
    discoverSwipeLearned = true
    const hint = $('discover-deck').querySelector('.discover-swipe-hint')
    if (hint) hint.hidden = true
    try { window.localStorage.setItem(swipeHintKey, '1') } catch {}
  }

  function renderDiscoverDeck() {
    const deck = $('discover-deck')
    if (!deck) return
    deck.textContent = ''
    if (discoverError) {
      const error = document.createElement('p')
      error.className = 'muted-note'
      error.textContent = discoverError
      deck.append(error)
      return
    }
    if (discoverIndex >= discoverPlaces.length) {
      const title = document.createElement('h2')
      title.className = 'discover-empty-title'
      title.textContent = discoverIndex > 0 ? text.discoverFinished : text.discoverEmpty
      const empty = document.createElement('p')
      empty.className = 'muted-note'
      empty.textContent = text.discoverMore
      const cat = document.createElement('img')
      cat.className = 'discover-cat'
      cat.alt = ''
      deck.append(title, empty, cat)
      syncDiscoverAnimation()
      return
    }
    const levels = [0, 1, 2]
    const cards = []
    for (const level of levels) {
      const idx = discoverIndex + level
      if (idx >= discoverPlaces.length) break
      const card = renderDiscoverCard(discoverPlaces[idx], level)
      cards.push(card)
      deck.append(card)
    }
    const top = cards[0]
    if (!top) return
    if (!discoverHasMore && discoverPlaces.length - discoverIndex <= 3
      && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      preloadDiscoverAnimation()
    }
    attachDiscoverSwipe(top, cards)
  }

  function attachDiscoverSwipe(card, cards) {
    const nextCard = cards[1]
    let startX = 0
    let startY = 0
    let dragging = false
    let startTime = 0
    const threshold = () => card.offsetWidth * 0.35
    const likeStamp = card.querySelector('.discover-stamp-like')
    const nopeStamp = card.querySelector('.discover-stamp-nope')

    card.addEventListener('pointerdown', event => {
      dragging = true
      startX = event.clientX
      startY = event.clientY
      startTime = Date.now()
      card.setPointerCapture(event.pointerId)
      card.style.transition = 'none'
    })
    card.addEventListener('touchmove', event => {
      if (!dragging) return
      const touch = event.touches[0]
      if (Math.abs(touch.clientX - startX) > Math.abs(touch.clientY - startY)) event.preventDefault()
    }, { passive: false })
    card.addEventListener('pointermove', event => {
      if (!dragging) return
      const dx = event.clientX - startX
      const dy = event.clientY - startY
      const rot = Math.max(-18, Math.min(18, dx / 12))
      card.style.transform = 'translate(' + dx + 'px,' + dy + 'px) rotate(' + rot + 'deg)'
      const progress = Math.min(1, Math.abs(dx) / threshold())
      if (likeStamp) likeStamp.style.opacity = dx > 0 ? String(progress) : '0'
      if (nopeStamp) nopeStamp.style.opacity = dx < 0 ? String(progress) : '0'
      if (dx > 0) card.style.background = 'linear-gradient(135deg, rgba(46,125,50,' + (progress * 0.22).toFixed(3) + '), var(--surface))'
      else if (dx < 0) card.style.background = 'linear-gradient(135deg, var(--surface), rgba(180,35,24,' + (progress * 0.22).toFixed(3) + '))'
      else card.style.background = ''
      if (nextCard) {
        const s = 0.95 + progress * 0.05
        nextCard.style.transform = 'scale(' + s + ') translateY(' + (8 - progress * 8) + 'px)'
      }
    })
    card.addEventListener('pointerup', event => {
      if (!dragging) return
      dragging = false
      const dx = event.clientX - startX
      const elapsed = Math.max(1, Date.now() - startTime)
      const velocity = Math.abs(dx) / elapsed
      const horizontal = Math.abs(dx) > Math.abs(event.clientY - startY)
      const shouldAdvance = horizontal && (Math.abs(dx) >= threshold() || (Math.abs(dx) >= 24 && velocity > 0.5))
      if (shouldAdvance) {
        discoverAdvance(dx > 0, true)
      } else {
        card.style.transition = 'transform 300ms ease, background 200ms ease'
        card.style.transform = 'scale(1) translateY(0)'
        card.style.background = ''
        if (likeStamp) likeStamp.style.opacity = '0'
        if (nopeStamp) nopeStamp.style.opacity = '0'
        if (nextCard) nextCard.style.transform = 'scale(0.95) translateY(8px)'
      }
    })
    card.addEventListener('pointercancel', () => {
      dragging = false
      card.style.transition = 'transform 300ms ease, background 200ms ease'
      card.style.transform = 'scale(1) translateY(0)'
      card.style.background = ''
      if (likeStamp) likeStamp.style.opacity = '0'
      if (nopeStamp) nopeStamp.style.opacity = '0'
      if (nextCard) nextCard.style.transform = 'scale(0.95) translateY(8px)'
    })
  }

  function discoverAdvance(like, fromSwipe = false) {
    const deck = $('discover-deck')
    const card = deck?.querySelector('.discover-card')
    if (!card || card.dataset.advancing) return
    card.dataset.advancing = 'true'
    const place = discoverPlaces[discoverIndex]
    let saveRequest = Promise.resolve()
    if (place) {
      saveRequest = apiRequest('./api/place-like', { method: 'POST', body: { place_id: place.id, value: like ? 1 : -1 } })
        .then(() => { if (fromSwipe) markDiscoverSwipeLearned() })
        .catch(err => setStatus(errorMessage(err, text.discoverSaveError), 'discover'))
      discoverLast = { place, like }
    }
    if (like) discoverLikes++
    else discoverDislikes++
    if (place) discoverShown.push(place)
    discoverIndex++
    updateDiscoverCounts()
    saveRequest.then(() => {
      const personalPanel = $('discover-personal-panel')
      if (personalPanel && !personalPanel.hidden) window.refreshDiscoverPersonal?.()
      const globalPanel = $('discover-global-panel')
      if (globalPanel && !globalPanel.hidden) window.refreshDiscoverGlobal?.()
    })
    const undoBtn = $('discover-undo')
    if (undoBtn) undoBtn.hidden = false
    haptic('selection')
    if (telegram()?.HapticFeedback) {
      try { telegram().HapticFeedback.impactOccurred?.(like ? 'medium' : 'light') } catch {}
    }
    const reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const nextBatch = discoverHasMore && discoverIndex >= discoverPlaces.length
      ? fetchDiscoverBatch().catch(err => { discoverError = errorMessage(err, text.discoverUnavailable) })
      : null
    const finish = async () => {
      if (nextBatch) await nextBatch
      renderDiscoverDeck()
    }
    if (reduced) {
      card.style.transition = 'opacity 200ms ease'
      card.style.opacity = '0'
      setTimeout(finish, 200)
      return
    }
    const dir = like ? 1 : -1
    card.style.transition = 'transform 300ms ease, opacity 300ms ease'
    card.style.transform = 'translateX(' + (dir * 120) + '%) rotate(' + (dir * 30) + 'deg)'
    card.style.opacity = '0'
    setTimeout(finish, 300)
  }

  function discoverKeyHandler(event) {
    if ($('discover-view')?.hidden || event.defaultPrevented || event.target?.closest?.('#workspace-dock, input, textarea, select')) return
    if (event.key === 'ArrowLeft') { event.preventDefault(); discoverAdvance(false) }
    else if (event.key === 'ArrowRight') { event.preventDefault(); discoverAdvance(true) }
    else if (event.key === 'Backspace') { event.preventDefault(); const u = $('discover-undo'); if (u && !u.hidden) u.click() }
  }

  async function loadDiscover() {
    const poster = new Image()
    poster.src = './match-cat.webp'
    $('discover-title').textContent = text.discoverTitle
    $('discover-rank-title').textContent = text.rankTitle
    $('discover-rank').setAttribute('aria-label', text.rankFilterAria)
    $('discover-city').setAttribute('aria-label', text.rankCityAria)
    $('discover-hint').textContent = text.discoverHint
    $('discover-nope').setAttribute('aria-label', text.discoverPass)
    $('discover-like').setAttribute('aria-label', text.discoverLike)
    $('discover-undo').setAttribute('aria-label', text.discoverUndo)
    discoverPlaces = []
    discoverHasMore = false
    discoverShown = []
    discoverIndex = 0
    discoverLikes = 0
    discoverDislikes = 0
    discoverLast = null
    discoverError = ''
    updateDiscoverCounts()
    if (!discoverCity) discoverCity = catalogCity || ''
    if (!discoverCityID && Number.isSafeInteger(Number(city)) && Number(city) > 0) discoverCityID = Number(city)
    const citySelect = $('discover-city')
    const syncCityOptions = cities => {
      if (!citySelect) return
      const set = new Set(cities.filter(Boolean))
      if (discoverCity) set.add(discoverCity)
      const prev = citySelect.value
      citySelect.textContent = ''
      for (const c of set) {
        const opt = document.createElement('option')
        opt.value = c
        opt.textContent = c
        citySelect.append(opt)
      }
      if (prev && set.has(prev)) citySelect.value = prev
      else if (discoverCity && set.has(discoverCity)) citySelect.value = discoverCity
      else if (citySelect.options.length) {
        discoverCity = citySelect.options[0].value
        citySelect.value = discoverCity
      }
    }
    if (citySelect) {
      citySelect.hidden = false
      syncCityOptions([])
      citySelect.onchange = () => {
        haptic('selection')
        discoverCity = citySelect.value
        discoverCityID = (discoverCity === catalogCity || discoverCity === cityName) && Number.isSafeInteger(Number(city)) && Number(city) > 0 ? Number(city) : 0
        const globalPanel = $('discover-global-panel')
        if (globalPanel && !globalPanel.hidden) refreshGlobal()
        else refreshPersonal()
      }
    }
    const normalize = value => Array.isArray(value)
      ? value
      : (Array.isArray(value?.places) ? value.places
        : (Array.isArray(value?.items) ? value.items
          : (Array.isArray(value?.results) ? value.results : [])))
    const filterByCity = items => discoverCity
      ? items.filter(item => {
          const c = item?.city_name || item?.city || ''
          return !c || String(c).toLowerCase() === discoverCity.toLowerCase()
        })
      : items
    const renderRankCell = (icon, value, label) => {
      const cell = document.createElement('span')
      cell.className = 'rank-count'
      if (value) {
        cell.setAttribute('role', 'img')
        cell.setAttribute('aria-label', label + ': ' + value)
      }
      const iconEl = document.createElement('span')
      iconEl.className = 'rank-count-icon'
      iconEl.textContent = value ? icon : ''
      const valueEl = document.createElement('span')
      valueEl.className = 'rank-count-value'
      valueEl.textContent = value ? String(value) : ''
      cell.append(iconEl, valueEl)
      return cell
    }
    const renderRankList = items => {
      const list = document.createElement('div')
      if (!items.length) {
        const empty = document.createElement('p')
        empty.className = 'muted-note'
        empty.textContent = text.empty
        list.append(empty)
        return list
      }
      for (const item of items) {
        const row = document.createElement('div')
        row.className = 'rank-row'
        const name = document.createElement('span')
        name.className = 'rank-name'
        name.textContent = item?.name || ''
        row.append(name, renderRankCell('❤️', item?.likes, text.rankLikes), renderRankCell('×', item?.dislikes, text.rankPasses))
        list.append(row)
      }
      return list
    }
    const collectCities = items => items.map(i => i?.city_name || i?.city).filter(Boolean)
    async function refreshPersonal() {
      const panel = $('discover-personal-panel')
      if (!panel) return
      panel.hidden = false
      panel.textContent = text.loading
      try {
        const search = {}
        if (discoverCityID) search.city = String(discoverCityID)
        const data = await apiRequest('./api/discover/likes', { search })
        const items = filterByCity(normalize(data))
        panel.textContent = ''
        panel.append(renderRankList(items))
        if (citySelect) syncCityOptions(collectCities(normalize(data)).concat(Array.from(citySelect.options).map(o => o.value)))
      } catch (err) {
        panel.textContent = errorMessage(err, text.discoverUnavailable)
      }
    }
    async function refreshGlobal() {
      const panel = $('discover-global-panel')
      if (!panel) return
      panel.hidden = false
      panel.textContent = text.loading
      try {
        const search = {}
        if (discoverCityID) search.city = String(discoverCityID)
        const data = await apiRequest('./api/discover/likes/top', { search })
        const items = filterByCity(normalize(data))
        panel.textContent = ''
        panel.append(renderRankList(items))
        if (citySelect) syncCityOptions(collectCities(normalize(data)).concat(Array.from(citySelect.options).map(o => o.value)))
      } catch (err) {
        panel.textContent = errorMessage(err, text.discoverUnavailable)
      }
    }
    const rankSelect = $('discover-rank')
    const showRank = kind => {
      const personal = kind !== 'global'
      const personalPanel = $('discover-personal-panel')
      const globalPanel = $('discover-global-panel')
      if (personalPanel) personalPanel.hidden = !personal
      if (globalPanel) globalPanel.hidden = personal
      if (rankSelect) rankSelect.value = personal ? 'personal' : 'global'
      return personal ? refreshPersonal() : refreshGlobal()
    }
    if (rankSelect) {
      rankSelect.textContent = ''
      for (const [value, label] of [['personal', text.rankMine], ['global', text.rankAll]]) {
        const opt = document.createElement('option')
        opt.value = value
        opt.textContent = label
        rankSelect.append(opt)
      }
      rankSelect.onchange = () => { haptic('selection'); return showRank(rankSelect.value) }
    }
    window.refreshDiscoverPersonal = refreshPersonal
    window.refreshDiscoverGlobal = refreshGlobal
    window.syncDiscoverCityOptions = () => {}
    showRank('personal')
    $('discover-nope').onclick = () => discoverAdvance(false)
    $('discover-like').onclick = () => discoverAdvance(true)
    document.addEventListener('keydown', discoverKeyHandler)
    try {
      setStatus(text.loading, 'discover')
      await fetchDiscoverBatch()
      setStatus('', 'discover')
    } catch (err) {
      discoverError = errorMessage(err, text.discoverUnavailable)
      setStatus('', 'discover')
    }
    renderDiscoverDeck()
    const undoBtn = $('discover-undo')
    if (undoBtn) {
      undoBtn.hidden = true
      undoBtn.onclick = () => {
        if (!discoverLast) return
        const { place, like } = discoverLast
        if (like) discoverLikes = Math.max(0, discoverLikes - 1)
        else discoverDislikes = Math.max(0, discoverDislikes - 1)
        discoverShown.pop()
        discoverIndex = Math.max(0, discoverIndex - 1)
        discoverLast = null
        undoBtn.hidden = true
        apiRequest('./api/place-like', { method: 'POST', body: { place_id: place.id, value: 0 } })
          .catch(err => setStatus(errorMessage(err, text.discoverSaveError), 'discover'))
        renderDiscoverDeck()
        updateDiscoverCounts()
        const personalPanel = $('discover-personal-panel')
        if (personalPanel && !personalPanel.hidden) window.refreshDiscoverPersonal?.()
        const globalPanel = $('discover-global-panel')
        if (globalPanel && !globalPanel.hidden) window.refreshDiscoverGlobal?.()
      }
    }
  }

  function showNearbyActions(message) {
    setStatus(message)
    retryLocationBtn.textContent = workspaceCity && !isNearbyView ? text.myLocation : text.retryLocation
    retryLocationBtn.hidden = !canInteract
    nearbyActions.hidden = false
  }

  async function loadPlaces() {
    const request = ++catalogRequest
    nearbyActions.hidden = true
    if (singlePlaceID) {
      await bootSinglePlace(request)
      return
    }
    if (canInteract && isNearbyView && !keepCityOnNearby && !workspaceCityChecked) {
      setStatus(text.loading)
      try {
        const { preferred } = await apiRequest('./api/cities')
        if (request !== catalogRequest || cityRefreshPending) return
        workspaceCityChecked = true
        if (preferred?.id && preferred.name) workspaceCity = preferred
        if (workspaceView !== 'nearby') { mapStarted = false; return }
        if (workspaceCity) { await showSelectedCity(); return }
      } catch (err) {
        if (request === catalogRequest) showNearbyActions(errorMessage(err, text.unavailable))
        return
      }
    }
    if (workspaceCity && !nearbyMode) {
      const selected = workspaceCity
      setStatus(text.loading)
      try {
        const data = await apiRequest('./api/places', { search: { city: String(selected.id) } })
        if (request !== catalogRequest) return
        if (!Array.isArray(data.places) || !data.places.length) showNearbyActions(selected.name + ': ' + text.empty)
        else renderPlacesData({ ...data, city: data.city || selected.name })
      } catch (err) {
        if (request === catalogRequest) showNearbyActions(errorMessage(err, text.unavailable))
      }
      return
    }
    if (nearbyMode) {
      if (!canInteract) {
        showNearbyActions(text.unauthorized)
        return
      }
      setStatus(text.locationIntro + ' ' + text.locating)
      await new Promise(resolve => nextFrame(() => nextFrame(resolve)))
      if (request !== catalogRequest) return
      if (workspaceView !== 'nearby') { mapStarted = false; return }
      const coords = await requestUserLocationOnce()
      if (request !== catalogRequest) return
      if (!coords) {
        showNearbyActions(text.locationDenied)
        return
      }
      userCoords = coords
      setStatus(text.loading)
      try {
        const data = await apiRequest('./api/nearby', {
          method: 'POST',
          body: { lat: coords.latitude, lon: coords.longitude, ...(keepCityOnNearby ? { keep_city: true } : {}) },
        })
        if (request !== catalogRequest) return
        const nearest = Array.isArray(data.places) && data.places.find(place => Number.isFinite(place.distance_m) && place.distance_m <= 3000)
        cacheNearbyLocation(data.city && nearest ? { city: data.city, nearestID: nearest.id, coords, at: Date.now() } : null)
        if (!Array.isArray(data.places) || !data.places.length) showNearbyActions(text.empty)
        else renderPlacesData(data)
      } catch (err) {
        if (request === catalogRequest) showNearbyActions(errorMessage(err, text.unavailable))
      }
      return
    }
    if (Boolean(city) === Boolean(nearby)) {
      setStatus(text.missing)
      return
    }
    if (isNearbyView && canInteract) {
      requestUserLocationOnce().then(coords => {
        if (!coords || request !== catalogRequest) return
        userCoords = coords
        applyUserLocation(coords)
        if (map && stage.classList.contains('ready')) {
          fitNearbyBounds()
          showPosition()
        }
      })
    }
    setStatus(text.loading)
    try {
      const data = await apiRequest('./api/places', {
        search: nearby ? { nearby } : { city },
      })
      if (request === catalogRequest) renderPlacesData(data)
    } catch (err) {
      if (request === catalogRequest) setStatus(errorMessage(err, text.unavailable))
    }
  }

  function setupKeyboardViewport() {
    const viewport = window.visualViewport
    const height = () => viewport?.height || window.innerHeight
    let restingHeight = height()
    let open = false
    let width = window.innerWidth
    const isTextField = el => el?.matches?.('textarea, input:not([type]), input:is([type=text], [type=search], [type=url], [type=email], [type=tel], [type=password], [type=number])')
    const update = () => {
      const visibleHeight = height()
      const editing = isTextField(document.activeElement)
      if (window.innerWidth !== width) {
        width = window.innerWidth
        restingHeight = Math.max(window.innerHeight, visibleHeight)
        open = false
      }
      if (!open && !editing || visibleHeight > restingHeight) restingHeight = visibleHeight
      const resized = restingHeight - visibleHeight > 100
      const covered = Math.max(0, Math.round(window.innerHeight - visibleHeight - (viewport?.offsetTop || 0)))
      open = (!viewport || viewport.scale === 1) && (editing || open) && (resized || covered > 100)
      document.body.classList.toggle('workspace-keyboard', open)
      document.documentElement.style.setProperty('--kb-offset', (open ? covered : 0) + 'px')
    }
    viewport?.addEventListener('resize', update)
    viewport?.addEventListener('scroll', update)
    window.addEventListener('resize', update)
    document.addEventListener('focusin', update)
    document.addEventListener('focusout', () => requestAnimationFrame(update))
  }

  function reportClientVersion() {
    if (!canInteract) return
    const version = String(telegram()?.version || '').trim()
    apiRequest('./api/client', { method: 'POST', body: { version } }).catch(() => {})
  }

  setupKeyboardViewport()
  reportClientVersion()
  if (canInteract && $('workspace-dock') && typeof window.createShavWorkspace === 'function') {
    workspaceDock = window.createShavWorkspace({
      $, lang, text, api: apiRequest, haptic, feedback: setFeedback, error: errorMessage,
      selectView: showWorkspace, onCitySaved, loadMapLibrary, mapStyle, cityMapFrame, addMapAttribution, createLocateControl, requestUserLocation, nearbyZoom, knownLocationForCity,
      openPlace: (id, dish) => { if (Number.isSafeInteger(id) && id > 0) location.assign(workspaceURL('', { place: id, dish })) },
      reloadLanguage: changeWorkspaceLanguage,
    })
    $('workspace-dock').hidden = false
    document.body.classList.add('has-workspace-dock')
  }
  showWorkspace(viewParam === 'discover' ? 'discover'
    : workspaceDock && (viewParam === 'profile' || viewParam === 'add') ? viewParam : 'nearby')
})()
