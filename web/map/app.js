(() => {
  'use strict'

  const $ = id => document.getElementById(id)
  const telegram = () => window.Telegram?.WebApp
  const query = new URLSearchParams(location.search)
  const nearby = query.get('nearby')
  const nearbyMode = query.get('mode') === 'nearby'
  const isNearbyView = Boolean(nearby) || nearbyMode
  const city = query.get('city')
  const placeParam = Number(query.get('place'))
  const dishParam = Number(query.get('dish'))
  const singlePlaceID = Number.isSafeInteger(placeParam) && placeParam > 0 ? placeParam : 0
  const initialDishID = Number.isSafeInteger(dishParam) && dishParam > 0 ? dishParam : 0
  const language = (query.get('lang') || telegram()?.initDataUnsafe?.user?.language_code || navigator.language).split('-')[0]
  const lang = ['ru', 'en', 'ka'].includes(language) ? language : 'en'

  const text = {
    ru: {
      title: 'Шаурма на карте', placeTitle: 'Карточка заведения',
      sortDistance: 'По расстоянию', sortRating: 'По рейтингу', sortReviews: 'По числу оценок',
      onlyConfirmed: 'Только с шаурмой в меню', list: 'Список заведений',
      listWithUnpinned: 'Список заведений ({total} · {unpinned} без метки)',
      unpinnedSummary: 'ещё {n} без метки — ниже в списке',
      unpinnedHeading: 'Без точки на карте', noPin: 'без метки',
      noPinNote: 'Точка на карте не указана.',
      loading: 'Загружаю…', mapLoading: 'Загружаю карту…',
      locating: 'Определяю геопозицию…',
      locationDenied: 'Не удалось получить геопозицию. Разреши доступ к геолокации или выбери город в боте.',
      retryLocation: 'Повторить',
      mapError: 'Карта не загрузилась. Заведения и оценки доступны ниже.',
      here: 'Ты здесь',
      empty: 'В этой выдаче пока нет заведений.',
      expired: 'Поиск устарел. Вернись в бот и снова нажми «Рядом со мной».',
      unauthorized: 'Открой панель из Telegram-бота.',
      unavailable: 'Не удалось загрузить данные. Попробуй открыть ещё раз.',
      cityMissing: 'Город не найден. Выбери другой город в боте.',
      missing: 'Открой панель из города, поиска «Рядом» или карточки в боте.',
      google: 'Google Карты', yandex: 'Яндекс Карты',
      unrated: 'Пока без оценок', uncertain: 'Неизвестно, есть ли шаурма в меню',
      straight: 'по прямой', metres: 'м', kilometres: 'км',
      pioneer: 'Первооткрыватель: {name}',
      saveWant: '☆ Хочу сходить', saveFav: '☆ В избранное', saved: '★ Сохранено',
      ratePlace: 'Оценка заведения', rateDish: 'Оценка блюда',
      myRating: 'Твоя оценка: ★ {score}', draftHint: 'Выбери на дуге и нажми «Сохранить»',
      unsavedDraft: 'Новая оценка: ★ {score}',
      saveScore: 'Сохранить', updateScore: 'Обновить', deleteScore: 'Удалить',
      saving: 'Сохраняю…', ratingSaved: '✓ Сохранено',
      deleting: 'Удаляю…', ratingDeleted: '✓ Оценка удалена',
      rateAuth: 'Сессия устарела. Открой панель заново из бота.',
      rateMissing: 'Запись не найдена.',
      rateLimit: 'Достигнут дневной лимит.',
      actionInvalid: 'Проверь введённые данные.',
      rateUnavailable: 'Не удалось выполнить запрос. Попробуй ещё раз.',
      reviewsTitle: 'Отзывы', reviewsEmpty: 'Пока нет текстовых отзывов.',
      reviewPlaceholder: 'Короткий отзыв (до 300 символов)…',
      reviewSave: 'Сохранить отзыв', reviewSaved: '✓ Отзыв сохранён',
      reviewNeedScore: 'Поставь оценку выше, чтобы добавить текстовый отзыв.',
      dishesTitle: 'Блюда', dishesEmpty: 'Блюд пока нет — добавь первое.',
      addDishBtn: '+ Добавить блюдо', dishNamePh: 'Название блюда (напр. Классическая)',
      dishPricePh: 'Цена (необязательно, напр. 14)', dishAddSubmit: 'Добавить', cancel: 'Отмена',
      dishAdded: '✓ Блюдо добавлено', priceLabel: 'Цена: {price}', noPrice: 'Цена не указана',
      editPrice: 'Изменить цену', setPrice: 'Указать цену', priceSaved: '✓ Цена обновлена',
      priceEditPh: 'Новая цена (или - чтобы очистить)', priceSaveBtn: 'Сохранить цену',
      ariaArc: 'Шкала оценки от 1.0 до 5.0',
    },
    en: {
      title: 'Shawarma map', placeTitle: 'Place card',
      sortDistance: 'By distance', sortRating: 'By rating', sortReviews: 'By rating count',
      onlyConfirmed: 'Only with shawarma on the menu', list: 'List of places',
      listWithUnpinned: 'List of places ({total} · {unpinned} without a pin)',
      unpinnedSummary: '{n} more without a pin in the list below',
      unpinnedHeading: 'Not on the map', noPin: 'no pin',
      noPinNote: 'No map pin set yet.',
      loading: 'Loading…', mapLoading: 'Loading the map…',
      locating: 'Getting your location…',
      locationDenied: 'Could not get your location. Allow location access or choose a city in the bot.',
      retryLocation: 'Retry',
      mapError: 'Map could not load. Places and rating controls stay available below.',
      here: 'You are here',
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
      saveWant: '☆ Want to go', saveFav: '☆ Favorite', saved: '★ Saved',
      ratePlace: 'Rate this place', rateDish: 'Rate this dish',
      myRating: 'My rating: ★ {score}', draftHint: 'Drag the arc and tap Save',
      unsavedDraft: 'Selected: ★ {score}',
      saveScore: 'Save', updateScore: 'Update', deleteScore: 'Delete',
      saving: 'Saving…', ratingSaved: '✓ Saved',
      deleting: 'Removing…', ratingDeleted: '✓ Rating removed',
      rateAuth: 'Session expired. Reopen the panel from the bot.',
      rateMissing: 'Item not found.',
      rateLimit: 'Daily limit reached.',
      actionInvalid: 'Please check your input.',
      rateUnavailable: 'Request failed. Try again.',
      reviewsTitle: 'Reviews', reviewsEmpty: 'No text reviews yet.',
      reviewPlaceholder: 'Short review (up to 300 chars)…',
      reviewSave: 'Save review', reviewSaved: '✓ Review saved',
      reviewNeedScore: 'Save a score above to write a text review.',
      dishesTitle: 'Dishes', dishesEmpty: 'No dishes yet — add the first one.',
      addDishBtn: '+ Add dish', dishNamePh: 'Dish name (e.g. Classic)',
      dishPricePh: 'Price (optional, e.g. 14)', dishAddSubmit: 'Add dish', cancel: 'Cancel',
      dishAdded: '✓ Dish added', priceLabel: 'Price: {price}', noPrice: 'No price set',
      editPrice: 'Update price', setPrice: 'Set price', priceSaved: '✓ Price updated',
      priceEditPh: 'New price (or - to clear)', priceSaveBtn: 'Save price',
      ariaArc: 'Rating slider from 1.0 to 5.0',
    },
    ka: {
      title: 'შაურმა რუკაზე', placeTitle: 'ობიექტის ბარათი',
      sortDistance: 'მანძილით', sortRating: 'რეიტინგით', sortReviews: 'შეფასებების რაოდენობით',
      onlyConfirmed: 'მხოლოდ მენიუში შაურმით', list: 'ობიექტების სია',
      listWithUnpinned: 'ობიექტების სია ({total} · {unpinned} ნიშნულის გარეშე)',
      unpinnedSummary: 'კიდევ {n} ნიშნულის გარეშე — ქვემოთ სიაში',
      unpinnedHeading: 'რუკაზე წერტილის გარეშე', noPin: 'ნიშნულის გარეშე',
      noPinNote: 'რუკაზე წერტილი მითითებული არ არის.',
      loading: 'იტვირთება…', mapLoading: 'რუკა იტვირთება…',
      locating: 'მდებარეობის დადგენა…',
      locationDenied: 'მდებარეობის მიღება ვერ მოხერხდა. დაუშვი წვდომა ან აირჩიე ქალაქი ბოტში.',
      retryLocation: 'თავიდან',
      mapError: 'რუკა ვერ ჩაიტვირთა. ობიექტები და შეფასება ქვემოთაა.',
      here: 'შენ აქ ხარ',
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
      saveWant: '☆ წასვლა მინდა', saveFav: '☆ რჩეულებში', saved: '★ შენახულია',
      ratePlace: 'ობიექტის შეფასება', rateDish: 'კერძის შეფასება',
      myRating: 'ჩემი შეფასება: ★ {score}', draftHint: 'აირჩიე რკალზე და დააჭირე შენახვას',
      unsavedDraft: 'არჩეული: ★ {score}',
      saveScore: 'შენახვა', updateScore: 'განახლება', deleteScore: 'წაშლა',
      saving: 'ინახება…', ratingSaved: '✓ შენახულია',
      deleting: 'იშლება…', ratingDeleted: '✓ შეფასება წაიშალა',
      rateAuth: 'სესია ამოიწურა. გახსენი პანელი თავიდან ბოტიდან.',
      rateMissing: 'ჩანაწერი ვერ მოიძებნა.',
      rateLimit: 'დღიური ლიმიტი ამოიწურა.',
      actionInvalid: 'შეამოწმე შეყვანილი მონაცემები.',
      rateUnavailable: 'მოთხოვნა ვერ შესრულდა. სცადე ისევ.',
      reviewsTitle: 'მიმოხილვები', reviewsEmpty: 'ტექსტური მიმოხილვა ჯერ არ არის.',
      reviewPlaceholder: 'მოკლე მიმოხილვა (300 სიმბოლომდე)…',
      reviewSave: 'მიმოხილვის შენახვა', reviewSaved: '✓ მიმოხილვა შენახულია',
      reviewNeedScore: 'ჯერ დააყენე შეფასება, რომ დაწერო მიმოხილვა.',
      dishesTitle: 'კერძები', dishesEmpty: 'კერძები ჯერ არ არის — დაამატე პირველი.',
      addDishBtn: '+ კერძის დამატება', dishNamePh: 'კერძის სახელი',
      dishPricePh: 'ფასი (არასავალდებულო)', dishAddSubmit: 'დამატება', cancel: 'გაუქმება',
      dishAdded: '✓ კერძი დაემატა', priceLabel: 'ფასი: {price}', noPrice: 'ფასი არ არის მითითებული',
      editPrice: 'ფასის შეცვლა', setPrice: 'ფასის მითითება', priceSaved: '✓ ფასი განახლდა',
      priceEditPh: 'ახალი ფასი (ან - გასასუფთავებლად)', priceSaveBtn: 'ფასის შენახვა',
      ariaArc: 'შეფასების შკალა 1.0-დან 5.0-მდე',
    },
  }[lang]

  const scoreFmt = new Intl.NumberFormat(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 })
  const countFmt = new Intl.NumberFormat(lang)
  const kmFmt = new Intl.NumberFormat(lang, { maximumFractionDigits: 1 })
  const formatDistance = m => m < 1000
    ? countFmt.format(m) + ' ' + text.metres
    : kmFmt.format(m / 1000) + ' ' + text.kilometres
  const svgNS = 'http://www.w3.org/2000/svg'
  const ARC_CX = 120
  const ARC_CY = 120
  const ARC_R = 96
  const ARC_LEN = Math.PI * ARC_R

  const status = $('status')
  const retryLocationBtn = $('retry-location')
  const stage = $('stage')
  const filter = $('filter')
  const sortButton = $('sort')
  const placeRefs = new Map()
  const launchInitData = new URLSearchParams(location.hash.slice(1)).get('tgWebAppData') || ''
  const getInitData = () => telegram()?.initData || launchInitData || ''

  let map
  let position
  let userCoords = null
  let catalogCity = ''
  let chosen
  let chosenDetail
  let activeDishID = initialDishID
  let detailSeq = 0
  let placeArcPlaceID = 0
  let placeArcCtrl = null
  let dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
  let pinnedPlaces = []
  let unpinnedPlaces = []
  let hideUncertain = false
  let sortIndex = 0
  let sortModes = isNearbyView ? ['distance', 'rating', 'reviews'] : ['rating', 'reviews']
  const sortLabels = { distance: text.sortDistance, rating: text.sortRating, reviews: text.sortReviews }
  const countOf = place => place.count || 0
  const scoreOf = place => countOf(place) ? place.score : 0
  const comparators = {
    distance: (a, b) => (a.distance_m ?? Infinity) - (b.distance_m ?? Infinity),
    rating: (a, b) => scoreOf(b) - scoreOf(a) || countOf(b) - countOf(a),
    reviews: (a, b) => countOf(b) - countOf(a) || scoreOf(b) - scoreOf(a),
  }

  document.documentElement.lang = lang
  document.title = singlePlaceID ? text.placeTitle : text.title
  $('title').textContent = singlePlaceID ? text.placeTitle : text.title
  $('map').setAttribute('aria-label', text.title)
  $('google-link').textContent = text.google
  $('yandex-link').textContent = text.yandex
  for (const labelText of [text.saveWant, text.saveFav, text.saved]) {
    const span = document.createElement('span')
    span.textContent = labelText
    $('save-place-sizer').append(span)
  }
  $('dishes-title').textContent = text.dishesTitle
  $('toggle-add-dish').textContent = text.addDishBtn
  $('dish-name-input').placeholder = text.dishNamePh
  $('dish-price-input').placeholder = text.dishPricePh
  $('dish-add-submit').textContent = text.dishAddSubmit
  $('dish-add-cancel').textContent = text.cancel
  retryLocationBtn.textContent = text.retryLocation
  retryLocationBtn.addEventListener('click', () => loadPlaces())
  filter.textContent = text.onlyConfirmed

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
    app.ready?.()
    app.expand?.()
    if (chosen) renderSelectedCard()
  }

  if (telegram()) connectTelegram()
  else document.querySelector('script[src^="https://telegram.org/"]').addEventListener('load', connectTelegram, { once: true })

  function haptic() {
    try { telegram()?.HapticFeedback?.selectionChanged?.() } catch {}
  }

  function setStatus(value) {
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

  function formatRangeText(place, pinned) {
    const parts = pinned
      ? [rating(place), Number.isFinite(place.distance_m) ? formatDistance(place.distance_m) : '']
      : [rating(place), text.noPin]
    return parts.filter(Boolean).join(' · ')
  }

  function updatePin(pin, place) {
    pin.textContent = rating(place) || (place.uncertain ? '?' : '●')
    pin.setAttribute('aria-label', [placeName(place), rating(place), place.uncertain ? text.uncertain : ''].filter(Boolean).join(', '))
  }

  function svgEl(tag, attrs = {}) {
    const node = document.createElementNS(svgNS, tag)
    for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, String(v))
    return node
  }

  async function apiRequest(path, { method = 'GET', search = null, body = null } = {}) {
    const endpoint = new URL(path, location.href)
    if (search) endpoint.search = new URLSearchParams(search)
    const initData = getInitData()
    const headers = {}
    if (initData) headers['X-Telegram-Init-Data'] = initData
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

  function errorMessage(err, fallback) {
    return ({ 400: text.actionInvalid, 401: text.rateAuth, 404: text.rateMissing, 410: text.expired, 429: text.rateLimit })[err?.status] || fallback
  }

  function createArcRater({ container, title, savedScore = 0, presets = [25, 37, 47], initialFeedback = null, onSave, onDelete }) {
    container.textContent = ''
    let confirmed = Number.isInteger(savedScore) && savedScore >= 10 && savedScore <= 50 ? savedScore : 0
    let draft = confirmed || 40
    let busy = false

    const head = document.createElement('div')
    head.className = 'rate-head'
    const label = document.createElement('span')
    label.className = 'rate-label'
    label.textContent = title
    const feedback = document.createElement('span')
    feedback.className = 'rate-feedback'
    feedback.setAttribute('role', 'status')
    if (initialFeedback?.msg) setFeedback(feedback, initialFeedback.msg, initialFeedback.state || '')
    head.append(label, feedback)

    const wrap = document.createElement('div')
    wrap.className = 'arc-rater'

    const gauge = document.createElement('div')
    gauge.className = 'arc-gauge'

    const arcPathD = `M ${ARC_CX - ARC_R} ${ARC_CY} A ${ARC_R} ${ARC_R} 0 0 1 ${ARC_CX + ARC_R} ${ARC_CY}`
    const svg = svgEl('svg', {
      class: 'arc-svg',
      viewBox: '0 0 240 138',
      role: 'slider',
      tabindex: '0',
      'aria-label': title || text.ariaArc,
      'aria-valuemin': '1',
      'aria-valuemax': '5',
      'aria-valuenow': (draft / 10).toFixed(1),
    })

    const track = svgEl('path', { class: 'arc-track', d: arcPathD })
    const fill = svgEl('path', {
      class: 'arc-fill',
      d: arcPathD,
      'stroke-dasharray': ARC_LEN.toFixed(2),
      'stroke-dashoffset': ARC_LEN.toFixed(2),
    })
    svg.append(track, fill)

    for (let whole = 10; whole <= 50; whole += 10) {
      const ratio = (whole - 10) / 40
      const angle = Math.PI * (1 - ratio)
      const cos = Math.cos(angle)
      const sin = Math.sin(angle)
      svg.append(svgEl('line', {
        class: 'arc-tick',
        x1: (ARC_CX + (ARC_R - 12) * cos).toFixed(1),
        y1: (ARC_CY - (ARC_R - 12) * sin).toFixed(1),
        x2: (ARC_CX + (ARC_R - 5) * cos).toFixed(1),
        y2: (ARC_CY - (ARC_R - 5) * sin).toFixed(1),
      }))
      const tickLabel = svgEl('text', {
        class: 'arc-tick-label',
        x: (ARC_CX + (ARC_R - 22) * cos).toFixed(1),
        y: (ARC_CY - (ARC_R - 22) * sin + 3).toFixed(1),
      })
      tickLabel.textContent = String(whole / 10)
      svg.append(tickLabel)
    }

    const thumb = svgEl('circle', { class: 'arc-thumb', cx: ARC_CX, cy: ARC_CY - ARC_R, r: 10 })
    svg.append(thumb)

    const readout = document.createElement('div')
    readout.className = 'arc-readout'
    const valueEl = document.createElement('div')
    valueEl.className = 'arc-value'
    const statusEl = document.createElement('div')
    statusEl.className = 'arc-status'
    readout.append(valueEl, statusEl)

    gauge.append(svg, readout)

    const stepRow = document.createElement('div')
    stepRow.className = 'arc-step-row'
    const minusBtn = document.createElement('button')
    minusBtn.type = 'button'
    minusBtn.className = 'arc-stepper'
    minusBtn.textContent = '−0.1'
    const presetRow = document.createElement('div')
    presetRow.className = 'arc-presets'
    const presetButtons = presets.map(scoreVal => {
      const btn = document.createElement('button')
      btn.type = 'button'
      btn.className = 'arc-preset'
      btn.dataset.score = String(scoreVal)
      btn.textContent = '★ ' + scoreFmt.format(scoreVal / 10)
      btn.setAttribute('aria-pressed', 'false')
      btn.addEventListener('click', () => {
        if (busy) return
        setDraft(scoreVal, true)
      })
      presetRow.append(btn)
      return btn
    })
    const plusBtn = document.createElement('button')
    plusBtn.type = 'button'
    plusBtn.className = 'arc-stepper'
    plusBtn.textContent = '+0.1'
    stepRow.append(minusBtn, presetRow, plusBtn)

    const actionRow = document.createElement('div')
    actionRow.className = 'arc-actions'
    const saveBtn = document.createElement('button')
    saveBtn.type = 'button'
    saveBtn.className = 'btn-save'
    const deleteBtn = document.createElement('button')
    deleteBtn.type = 'button'
    deleteBtn.className = 'btn-delete'
    deleteBtn.textContent = text.deleteScore
    actionRow.append(saveBtn, deleteBtn)

    wrap.append(gauge, stepRow, actionRow)
    container.append(head, wrap)

    function renderArc() {
      const clamped = Math.max(10, Math.min(50, draft))
      const ratio = (clamped - 10) / 40
      const angle = Math.PI * (1 - ratio)
      const tx = ARC_CX + ARC_R * Math.cos(angle)
      const ty = ARC_CY - ARC_R * Math.sin(angle)
      fill.setAttribute('stroke-dashoffset', (ARC_LEN * (1 - ratio)).toFixed(2))
      thumb.setAttribute('cx', tx.toFixed(1))
      thumb.setAttribute('cy', ty.toFixed(1))
      svg.setAttribute('aria-valuenow', (clamped / 10).toFixed(1))

      const formatted = scoreFmt.format(clamped / 10)
      valueEl.textContent = '★ ' + formatted
      if (confirmed > 0 && confirmed === clamped) {
        statusEl.textContent = text.myRating.replace('{score}', scoreFmt.format(confirmed / 10))
      } else if (confirmed > 0) {
        statusEl.textContent = text.unsavedDraft.replace('{score}', formatted)
      } else {
        statusEl.textContent = text.draftHint
      }
      saveBtn.textContent = confirmed > 0 ? text.updateScore : text.saveScore
      deleteBtn.hidden = confirmed === 0
      minusBtn.disabled = busy || clamped <= 10
      plusBtn.disabled = busy || clamped >= 50
      saveBtn.disabled = busy
      deleteBtn.disabled = busy
      for (const btn of presetButtons) {
        const val = Number(btn.dataset.score)
        btn.setAttribute('aria-pressed', String(val === clamped))
        btn.disabled = busy
      }
    }

    function setDraft(next, emitHaptic) {
      const clamped = Math.max(10, Math.min(50, Math.round(next)))
      if (clamped !== draft) {
        draft = clamped
        if (emitHaptic) haptic()
      }
      renderArc()
    }

    function scoreFromPointer(event) {
      const rect = svg.getBoundingClientRect()
      if (!rect || !rect.width || !rect.height) return draft
      const x = ((event.clientX - rect.left) / rect.width) * 240
      const y = ((event.clientY - rect.top) / rect.height) * 138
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
    svg.addEventListener('pointerdown', event => {
      if (busy) return
      dragging = true
      svg.dataset.dragging = 'true'
      try { svg.setPointerCapture?.(event.pointerId) } catch {}
      setDraft(scoreFromPointer(event), true)
    })
    svg.addEventListener('pointermove', event => {
      if (!dragging || busy) return
      setDraft(scoreFromPointer(event), true)
    })
    const stopDrag = event => {
      if (!dragging) return
      dragging = false
      delete svg.dataset.dragging
      try { svg.releasePointerCapture?.(event.pointerId) } catch {}
    }
    svg.addEventListener('pointerup', stopDrag)
    svg.addEventListener('pointercancel', stopDrag)

    svg.addEventListener('keydown', event => {
      if (busy) return
      if (event.key === 'ArrowRight' || event.key === 'ArrowUp') {
        event.preventDefault()
        setDraft(draft + 1, true)
      } else if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') {
        event.preventDefault()
        setDraft(draft - 1, true)
      } else if (event.key === 'Home') {
        event.preventDefault()
        setDraft(10, true)
      } else if (event.key === 'End') {
        event.preventDefault()
        setDraft(50, true)
      }
    })

    minusBtn.addEventListener('click', () => {
      if (!busy) setDraft(draft - 1, true)
    })
    plusBtn.addEventListener('click', () => {
      if (!busy) setDraft(draft + 1, true)
    })

    saveBtn.addEventListener('click', async () => {
      if (busy) return
      busy = true
      renderArc()
      setFeedback(feedback, text.saving)
      try {
        const result = await onSave(draft)
        if (Number.isInteger(result?.my_score) && result.my_score >= 10) {
          confirmed = result.my_score
          draft = result.my_score
        } else {
          confirmed = draft
        }
        setFeedback(feedback, text.ratingSaved, 'saved')
      } catch (err) {
        setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
      } finally {
        busy = false
        renderArc()
      }
    })

    deleteBtn.addEventListener('click', async () => {
      if (busy || !confirmed) return
      busy = true
      renderArc()
      setFeedback(feedback, text.deleting)
      try {
        await onDelete()
        confirmed = 0
        setFeedback(feedback, text.ratingDeleted, 'saved')
      } catch (err) {
        setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
      } finally {
        busy = false
        renderArc()
      }
    })

    renderArc()
    return {
      syncSaved(nextScore) {
        confirmed = Number.isInteger(nextScore) && nextScore >= 10 && nextScore <= 50 ? nextScore : 0
        if (confirmed > 0) draft = confirmed
        renderArc()
      },
      setFeedback(msg, state) {
        setFeedback(feedback, msg, state)
      },
    }
  }

  function renderReviewsBlock({ container, reviews, canRate, hasScore, onSubmit }) {
    container.textContent = ''
    const head = document.createElement('div')
    head.className = 'subpanel-head'
    const h3 = document.createElement('h3')
    const list = Array.isArray(reviews) ? reviews : []
    h3.textContent = list.length ? text.reviewsTitle + ' (' + countFmt.format(list.length) + ')' : text.reviewsTitle
    head.append(h3)
    container.append(head)

    if (list.length) {
      const ul = document.createElement('ul')
      ul.className = 'reviews-list'
      for (const rv of list) {
        const li = document.createElement('li')
        li.className = 'review-item'
        const meta = document.createElement('div')
        meta.className = 'review-meta'
        const author = document.createElement('span')
        author.textContent = rv.author || 'Anonymous'
        const rvScore = document.createElement('span')
        rvScore.className = 'review-score'
        rvScore.textContent = '★ ' + scoreFmt.format((rv.score || 0) / 10)
        meta.append(author, rvScore)
        li.append(meta)
        if (rv.text) {
          const body = document.createElement('p')
          body.className = 'review-text'
          body.textContent = rv.text
          li.append(body)
        }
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

    const form = document.createElement('form')
    form.className = 'review-form'
    const area = document.createElement('textarea')
    area.className = 'review-textarea'
    area.maxLength = 300
    area.placeholder = text.reviewPlaceholder
    const foot = document.createElement('div')
    foot.className = 'review-form-foot'
    const charCount = document.createElement('span')
    charCount.className = 'char-count'
    charCount.textContent = '0/300'
    const submitBtn = document.createElement('button')
    submitBtn.type = 'submit'
    submitBtn.className = 'btn-save'
    submitBtn.textContent = text.reviewSave
    const feedback = document.createElement('p')
    feedback.className = 'form-feedback'
    feedback.setAttribute('role', 'status')
    foot.append(charCount, submitBtn)
    form.append(area, foot, feedback)

    area.addEventListener('input', () => {
      charCount.textContent = area.value.length + '/300'
    })
    form.addEventListener('submit', async event => {
      event.preventDefault()
      const clean = area.value.trim()
      if (!clean) return
      submitBtn.disabled = true
      setFeedback(feedback, text.saving)
      try {
        await onSubmit(clean)
        area.value = ''
        charCount.textContent = '0/300'
        setFeedback(feedback, text.reviewSaved, 'saved')
      } catch (err) {
        setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
      } finally {
        submitBtn.disabled = false
      }
    })
    container.append(form)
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
    const canSave = Boolean(getInitData())
    btn.hidden = !canSave
    if (!canSave) return
    const saved = Boolean(chosenDetail?.saved)
    btn.setAttribute('aria-pressed', String(saved))
    const label = saved ? text.saved : ((place.my_score || 0) > 0 ? text.saveFav : text.saveWant)
    $('save-place-label').textContent = label
    btn.setAttribute('aria-label', label)
  }

  function syncPlaceInCatalog(updated) {
    if (!chosen || chosen.id !== updated.id) return
    if (Number.isInteger(updated.score)) chosen.score = updated.score
    if (Number.isInteger(updated.count)) chosen.count = updated.count
    chosen.my_score = Number.isInteger(updated.my_score) ? updated.my_score : 0
    if (typeof updated.uncertain === 'boolean') chosen.uncertain = updated.uncertain
    const ref = placeRefs.get(chosen.id)
    if (ref) {
      ref.listRange.textContent = formatRangeText(chosen, hasCoordinates(chosen))
      if (ref.pin) updatePin(ref.pin, chosen)
    }
    if (!singlePlaceID) {
      applyFilter()
      sortList()
    }
  }

  function renderDishes() {
    const ul = $('dishes-list')
    const empty = $('dishes-empty')
    ul.textContent = ''
    const dishes = Array.isArray(chosenDetail?.dishes) ? chosenDetail.dishes : []
    $('dishes-title').textContent = dishes.length
      ? text.dishesTitle + ' (' + countFmt.format(dishes.length) + ')'
      : text.dishesTitle
    empty.textContent = text.dishesEmpty
    empty.hidden = dishes.length > 0
    const canRate = Boolean(getInitData())
    $('toggle-add-dish').hidden = !canRate

    for (const dish of dishes) {
      const li = document.createElement('li')
      li.className = 'dish-card'
      const open = activeDishID === dish.id
      li.dataset.open = String(open)

      const rowBtn = document.createElement('button')
      rowBtn.type = 'button'
      rowBtn.className = 'dish-row'
      rowBtn.setAttribute('aria-expanded', String(open))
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
      if (dish.my_score > 0) subParts.push(text.myRating.replace('{score}', scoreFmt.format(dish.my_score / 10)))
      subEl.textContent = subParts.join(' · ')
      main.append(nameEl, subEl)

      const chevron = document.createElement('span')
      chevron.className = 'dish-chevron'
      chevron.textContent = open ? '▾' : '▸'
      rowBtn.append(main, chevron)
      rowBtn.addEventListener('click', () => {
        dishFeedbackFlash = { dishID: 0, msg: '', state: '' }
        activeDishID = activeDishID === dish.id ? 0 : dish.id
        renderDishes()
      })
      li.append(rowBtn)

      if (open) {
        const detailBox = document.createElement('div')
        detailBox.className = 'dish-detail'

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
          priceBar.append(editPriceBtn)

          priceForm = document.createElement('form')
          priceForm.className = 'inline-form'
          priceForm.hidden = true
          const priceInput = document.createElement('input')
          priceInput.type = 'text'
          priceInput.maxLength = 32
          priceInput.inputMode = 'decimal'
          priceInput.placeholder = text.priceEditPh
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
            if (!priceForm.hidden) {
              setFeedback(pfFeedback, '')
              priceInput.focus()
            }
          })
          pfCancel.addEventListener('click', () => {
            priceForm.hidden = true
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
        detailBox.append(priceBar)
        if (priceForm) detailBox.append(priceForm)

        if (canRate) {
          const dishRateSlot = document.createElement('div')
          dishRateSlot.className = 'rate-slot'
          detailBox.append(dishRateSlot)
          const initialFb = dishFeedbackFlash.dishID === dish.id ? dishFeedbackFlash : null
          createArcRater({
            container: dishRateSlot,
            title: text.rateDish,
            savedScore: dish.my_score || 0,
            initialFeedback: initialFb,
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
        detailBox.append(dishReviewsSlot)
        renderReviewsBlock({
          container: dishReviewsSlot,
          reviews: dish.reviews,
          canRate,
          hasScore: (dish.my_score || 0) > 0,
          onSubmit: async reviewText => {
            const resp = await apiRequest('./api/review', {
              method: 'POST',
              body: { dish_id: dish.id, text: reviewText },
            })
            if (Array.isArray(resp?.reviews)) dish.reviews = resp.reviews
            renderDishes()
          },
        })

        li.append(detailBox)
      }
      ul.append(li)
    }
  }

  function renderSelectedCard(focus = false) {
    const place = chosen
    if (!place) return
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

    const canRate = Boolean(getInitData())
    const rateSlot = $('place-rate-slot')
    rateSlot.hidden = !canRate
    if (canRate) {
      if (placeArcPlaceID !== place.id || !placeArcCtrl || !rateSlot.firstChild) {
        placeArcPlaceID = place.id
        placeArcCtrl = createArcRater({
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
        placeArcCtrl.syncSaved(place.my_score || 0)
      }
    } else {
      placeArcPlaceID = 0
      placeArcCtrl = null
      rateSlot.textContent = ''
    }

    const { googleHref, yandexHref } = externalMapURLs(place, chosenDetail)
    $('google-link').href = googleHref
    $('yandex-link').href = yandexHref

    renderReviewsBlock({
      container: $('place-reviews-slot'),
      reviews: chosenDetail?.reviews || [],
      canRate,
      hasScore: (place.my_score || 0) > 0,
      onSubmit: async reviewText => {
        const resp = await apiRequest('./api/review', {
          method: 'POST',
          body: { place_id: place.id, text: reviewText },
        })
        if (chosenDetail && Array.isArray(resp?.reviews)) chosenDetail.reviews = resp.reviews
        renderSelectedCard()
      },
    })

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
      if (data?.place) syncPlaceInCatalog(data.place)
      renderSelectedCard()
    } catch {}
  }

  function select(place, focus = false) {
    const changed = chosen?.id !== place.id
    chosen = place
    if (changed) {
      chosenDetail = null
      activeDishID = initialDishID && singlePlaceID === place.id ? initialDishID : 0
      $('add-dish-form').hidden = true
    }
    renderSelectedCard(focus)
    if (changed) refreshPlaceDetail(place.id, { preserveDish: activeDishID })
  }

  $('save-place').addEventListener('click', async () => {
    if (!chosen || !getInitData()) return
    const btn = $('save-place')
    btn.disabled = true
    try {
      const resp = await apiRequest('./api/place/save', {
        method: 'POST',
        body: { place_id: chosen.id },
      })
      if (!chosenDetail) chosenDetail = {}
      chosenDetail.saved = Boolean(resp?.saved)
      haptic()
      updateBookmarkButton(chosen)
    } catch {} finally {
      btn.disabled = false
    }
  })

  $('toggle-add-dish').addEventListener('click', () => {
    const form = $('add-dish-form')
    form.hidden = !form.hidden
    if (!form.hidden) {
      setFeedback($('add-dish-feedback'), '')
      $('dish-name-input').focus()
    }
  })

  $('dish-add-cancel').addEventListener('click', () => {
    $('add-dish-form').hidden = true
  })

  $('add-dish-form').addEventListener('submit', async event => {
    event.preventDefault()
    if (!chosen) return
    const name = $('dish-name-input').value.trim()
    const price = $('dish-price-input').value.trim()
    if (!name) return
    const submitBtn = $('dish-add-submit')
    const feedback = $('add-dish-feedback')
    submitBtn.disabled = true
    setFeedback(feedback, text.saving)
    try {
      const resp = await apiRequest('./api/dishes', {
        method: 'POST',
        body: { place_id: chosen.id, name, price },
      })
      if (!chosenDetail) chosenDetail = {}
      if (Array.isArray(resp?.dishes)) chosenDetail.dishes = resp.dishes
      activeDishID = Number.isInteger(resp?.dish_id) ? resp.dish_id : 0
      $('dish-name-input').value = ''
      $('dish-price-input').value = ''
      $('add-dish-form').hidden = true
      renderDishes()
    } catch (err) {
      setFeedback(feedback, errorMessage(err, text.rateUnavailable), 'error')
    } finally {
      submitBtn.disabled = false
    }
  })

  for (const id of ['google-link', 'yandex-link', 'osm-license']) {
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
    button.type = 'button'
    main.className = 'list-main'
    name.className = 'list-name'
    name.textContent = placeName(place)
    main.append(name)
    if (!pinned && place.address) {
      const sub = document.createElement('span')
      sub.className = 'list-sub'
      sub.textContent = place.address
      main.append(sub)
    }
    range.className = 'range'
    range.textContent = formatRangeText(place, pinned)
    button.append(main, range)
    button.addEventListener('click', () => {
      select(place, true)
      if (pinned && map && !map.getBounds().contains([place.lon, place.lat])) map.jumpTo({ center: [place.lon, place.lat] })
    })
    placeRefs.set(place.id, { listButton: button, listRange: range, pin: null })
    li.append(button)
    container.append(li)
  }

  function listTitle(pinnedCount, unpinnedCount) {
    const total = pinnedCount + unpinnedCount
    return pinnedCount && unpinnedCount
      ? text.listWithUnpinned.replace('{total}', countFmt.format(total)).replace('{unpinned}', countFmt.format(unpinnedCount))
      : text.list + ' (' + countFmt.format(total) + ')'
  }

  function applyFilter() {
    const shown = place => !(hideUncertain && place.uncertain)
    for (const place of pinnedPlaces.concat(unpinnedPlaces)) {
      const ref = placeRefs.get(place.id)
      if (!ref) continue
      const hidden = !shown(place)
      ref.listButton.closest('li').hidden = hidden
      if (ref.pin) ref.pin.hidden = hidden
    }
    const pinnedCount = pinnedPlaces.filter(shown).length
    const unpinnedCount = unpinnedPlaces.filter(shown).length
    $('list-title').textContent = listTitle(pinnedCount, unpinnedCount)
    $('unpinned').hidden = !unpinnedCount
    filter.hidden = !hideUncertain && !pinnedPlaces.concat(unpinnedPlaces).some(place => place.uncertain)
    filter.setAttribute('aria-pressed', String(hideUncertain))
    if (chosen && !shown(chosen)) {
      const replacement = pinnedPlaces.concat(unpinnedPlaces).find(shown)
      if (replacement) select(replacement)
    }
  }

  function sortContainer(container, places) {
    const sorted = [...places].sort(comparators[sortModes[sortIndex]])
    for (const place of sorted) {
      const li = placeRefs.get(place.id)?.listButton.closest('li')
      if (li) container.append(li)
    }
  }

  function sortList() {
    $('sort-label').textContent = sortLabels[sortModes[sortIndex]]
    sortContainer($('pinned-list'), pinnedPlaces)
    sortContainer($('unpinned-list'), unpinnedPlaces)
  }

  sortButton.addEventListener('click', () => {
    sortIndex = (sortIndex + 1) % sortModes.length
    sortList()
  })

  filter.addEventListener('click', () => {
    hideUncertain = !hideUncertain
    applyFilter()
  })

  function visibleList(pinned, unpinned) {
    $('list-title').textContent = listTitle(pinned.length, unpinned.length)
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

  async function loadMap(places) {
    let stopped = false
    let timer
    const failMap = () => {
      if (stopped) return
      stopped = true
      clearTimeout(timer)
      map?.remove()
      map = undefined
      stage.hidden = true
      setStatus(text.mapError)
    }
    timer = setTimeout(failMap, 12000)

    try {
      const base = 'https://cdn.jsdelivr.net/npm/maplibre-gl@5.24.1/dist/'
      const script = document.createElement('script')
      script.src = base + 'maplibre-gl.js'
      script.integrity = 'sha384-nXMl9YiLoSG5KBPTFgvxVuIqQQcqIvo0bFrvoEaGJC6r7IibIzF1S36Zbf/sKBtL'
      const css = document.createElement('link')
      css.rel = 'stylesheet'
      css.href = base + 'maplibre-gl.css'
      css.integrity = 'sha384-uTttxo/aOKbdE5RlD/SPzSDoDmNvGlUYPjONi2MN/b7c9HPSvW07OIuyP7uL6jxK'
      await Promise.all([loadResource(script), loadResource(css)])
      if (stopped) return

      const gl = window.maplibregl
      const dark = document.documentElement.dataset.theme === 'dark' ||
        (!document.documentElement.dataset.theme && matchMedia('(prefers-color-scheme: dark)').matches)
      stage.hidden = false
      const bounds = new gl.LngLatBounds()
      const nearbyPlaces = isNearbyView ? places.filter(place => Number.isFinite(place.distance_m)) : []
      const boundPlaces = nearbyPlaces.length ? nearbyPlaces : places
      for (const place of boundPlaces) {
        bounds.extend([place.lon, place.lat])
      }
      if (isNearbyView && userCoords && boundPlaces.some(place => distanceMetres(userCoords.latitude, userCoords.longitude, place.lat, place.lon) <= 100000)) {
        bounds.extend([userCoords.longitude, userCoords.latitude])
      }
      map = new gl.Map({
        container: 'map',
        style: 'https://tiles.openfreemap.org/styles/' + (dark ? 'dark' : 'positron'),
        bounds,
        fitBoundsOptions: { padding: 56, maxZoom: 16 },
        dragRotate: false,
        pitchWithRotate: false,
        touchPitch: false,
        attributionControl: false,
      })
      map.touchZoomRotate.disableRotation()
      map.addControl(new gl.NavigationControl({ showCompass: false }), 'bottom-right')
      map.addControl(new gl.AttributionControl({ compact: false }), 'bottom-left')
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
      if (chosen) renderSelectedCard()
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
      if (ref) ref.listRange.textContent = formatRangeText(place, true)
    }
    if (!sortModes.includes('distance')) {
      const currentMode = sortModes[sortIndex]
      sortModes = ['rating', 'distance', 'reviews']
      sortIndex = Math.max(0, sortModes.indexOf(currentMode))
    }
    if (updatedDistance && chosen && hasCoordinates(chosen)) renderSelectedCard()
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

  function showPosition() {
    const activeMap = map
    const done = value => {
      if (activeMap !== map || !map || !value || !coordinate(value.latitude, value.longitude)) return
      userCoords = value
      applyUserLocation(value)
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
    requestUserLocation().then(done)
  }

  async function bootSinglePlace() {
    setStatus(text.loading)
    try {
      const data = await apiRequest('./api/place', { search: { id: String(singlePlaceID) } })
      const place = data?.place
      if (!place || !place.id) {
        setStatus(text.rateMissing)
        return
      }
      $('list').hidden = true
      filter.hidden = true
      if (typeof data.city === 'string' && data.city) {
        $('summary').textContent = data.city
        $('summary').hidden = false
      }
      chosen = place
      chosenDetail = data
      activeDishID = initialDishID && Array.isArray(data.dishes) && data.dishes.some(d => d.id === initialDishID)
        ? initialDishID
        : 0
      pinnedPlaces = hasCoordinates(place) ? [place] : []
      unpinnedPlaces = hasCoordinates(place) ? [] : [place]
      $('places').hidden = false
      renderSelectedCard()
      if (hasCoordinates(place)) {
        setStatus(text.mapLoading)
        loadMap([place])
      } else {
        stage.hidden = true
        $('osm-attr').hidden = true
        setStatus('')
      }
    } catch (err) {
      setStatus(errorMessage(err, text.unavailable))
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
    const summaryParts = []
    if (typeof data.city === 'string' && data.city) summaryParts.push(data.city)
    if (pinned.length && unpinned.length) summaryParts.push(text.unpinnedSummary.replace('{n}', countFmt.format(unpinned.length)))
    if (summaryParts.length) {
      $('summary').textContent = summaryParts.join(' · ')
      $('summary').hidden = false
    }
    pinnedPlaces = pinned
    unpinnedPlaces = unpinned
    visibleList(pinned, unpinned)
    sortList()
    filter.hidden = !pinned.concat(unpinned).some(place => place.uncertain)
    select(pinned[0] || unpinned[0])
    $('places').hidden = false
    if (!pinned.length) {
      stage.hidden = true
      $('osm-attr').hidden = true
      setStatus('')
      return
    }
    setStatus(text.mapLoading)
    loadMap(pinned)
  }

  async function loadPlaces() {
    retryLocationBtn.hidden = true
    if (singlePlaceID) {
      await bootSinglePlace()
      return
    }
    if (nearbyMode) {
      setStatus(text.locating)
      const coords = await requestUserLocation()
      if (!coords) {
        setStatus(text.locationDenied)
        retryLocationBtn.hidden = false
        return
      }
      userCoords = coords
      setStatus(text.loading)
      try {
        const data = await apiRequest('./api/nearby', {
          method: 'POST',
          body: { lat: coords.latitude, lon: coords.longitude },
        })
        renderPlacesData(data)
      } catch (err) {
        setStatus(errorMessage(err, text.unavailable))
      }
      return
    }
    if (Boolean(city) === Boolean(nearby)) {
      setStatus(text.missing)
      return
    }
    setStatus(text.loading)
    try {
      const data = await apiRequest('./api/places', {
        search: nearby ? { nearby } : { city },
      })
      renderPlacesData(data)
    } catch (err) {
      setStatus(errorMessage(err, text.unavailable))
    }
  }

  loadPlaces()
})()
