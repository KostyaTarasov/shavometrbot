(() => {
  'use strict'

  const $ = id => document.getElementById(id)
  const telegram = () => window.Telegram?.WebApp
  const query = new URLSearchParams(location.search)
  const nearby = query.get('nearby')
  const city = query.get('city')
  const language = (query.get('lang') || telegram()?.initDataUnsafe?.user?.language_code || navigator.language).split('-')[0]
  const lang = ['ru', 'en', 'ka'].includes(language) ? language : 'en'
  const text = {
    ru: {
      title: 'Шаурма на карте', sortDistance: 'По расстоянию', sortRating: 'По рейтингу', sortReviews: 'По числу оценок', onlyConfirmed: 'Только с шаурмой в меню', list: 'Список заведений',
      listWithUnpinned: 'Список заведений ({total} · {unpinned} без метки)',
      unpinnedSummary: 'ещё {n} без метки — ниже в списке',
      unpinnedHeading: 'Без точки на карте', noPin: 'без метки',
      noPinNote: 'Точка на карте не указана — открой карточку в боте.',
      loading: 'Загружаю заведения…', mapLoading: 'Загружаю карту…',
      mapError: 'Карта не загрузилась. Заведения и маршруты доступны в списке.',
      here: 'Ты здесь',
      empty: 'В этой выдаче нет заведений с точкой на карте.',
      expired: 'Поиск устарел. Вернись в бот и снова нажми «Рядом со мной».',
      unauthorized: 'Открой эту карту из поиска «Рядом со мной» в боте.',
      unavailable: 'Не удалось загрузить заведения. Попробуй открыть карту ещё раз.',
      cityMissing: 'Город не найден. Выбери другой город в боте.',
      missing: 'Открой карту из списка города или поиска «Рядом со мной» в боте.',
      route: 'Пешком', card: 'Карточка в боте', unrated: 'Пока без оценок',
      uncertain: 'Неизвестно, есть ли шаурма в меню', straight: 'по прямой', metres: 'м', kilometres: 'км',
      rate: 'Оценить', myRating: 'Моя оценка: ★ {score}', saving: 'Сохраняю…', ratingSaved: '✓ Сохранено',
      deleting: 'Удаляю…', ratingDeleted: '✓ Оценка удалена',
      rateAuth: 'Сессия устарела. Открой карту заново из бота.', rateMissing: 'Заведение не найдено.',
      rateLimit: 'Достигнут дневной лимит оценок.', rateUnavailable: 'Не удалось сохранить оценку. Попробуй ещё раз.',
    },
    en: {
      title: 'Shawarma map', sortDistance: 'By distance', sortRating: 'By rating', sortReviews: 'By rating count', onlyConfirmed: 'Only with shawarma on the menu', list: 'List of places',
      listWithUnpinned: 'List of places ({total} · {unpinned} without a pin)',
      unpinnedSummary: '{n} more without a pin in the list below',
      unpinnedHeading: 'Not on the map', noPin: 'no pin',
      noPinNote: 'No map pin yet — open the place card in the bot.',
      loading: 'Loading places…', mapLoading: 'Loading the map…',
      mapError: 'The map could not load. Places and directions are available in the list.',
      here: 'You are here',
      empty: 'There are no places with a map pin in these results.',
      expired: 'This search has expired. Run “Nearby” again in the bot.',
      unauthorized: 'Open this map from “Nearby” in the bot.',
      unavailable: 'Places could not load. Try opening the map again.',
      cityMissing: 'City not found. Choose another city in the bot.',
      missing: 'Open the map from a city list or “Nearby” in the bot.',
      route: 'Walking directions', card: 'Open in the bot', unrated: 'Not yet rated',
      uncertain: 'Unknown whether shawarma is on the menu', straight: 'straight-line distance', metres: 'm', kilometres: 'km',
      rate: 'Rate', myRating: 'My rating: ★ {score}', saving: 'Saving…', ratingSaved: '✓ Saved',
      deleting: 'Removing…', ratingDeleted: '✓ Rating removed',
      rateAuth: 'Session expired. Reopen the map from the bot.', rateMissing: 'Place not found.',
      rateLimit: 'Daily rating limit reached.', rateUnavailable: 'Could not save rating. Try again.',
    },
    ka: {
      title: 'შაურმა რუკაზე', sortDistance: 'მანძილით', sortRating: 'რეიტინგით', sortReviews: 'შეფასებების რაოდენობით', onlyConfirmed: 'მხოლოდ მენიუში შაურმით', list: 'ობიექტების სია',
      listWithUnpinned: 'ობიექტების სია ({total} · {unpinned} ნიშნულის გარეშე)',
      unpinnedSummary: 'კიდევ {n} ნიშნულის გარეშე — ქვემოთ სიაში',
      unpinnedHeading: 'რუკაზე წერტილის გარეშე', noPin: 'ნიშნულის გარეშე',
      noPinNote: 'რუკაზე წერტილი მითითებული არ არის — გახსენი ბარათი ბოტში.',
      loading: 'ობიექტები იტვირთება…', mapLoading: 'რუკა იტვირთება…',
      mapError: 'რუკა ვერ ჩაიტვირთა. ობიექტები და მარშრუტები სიაშია.',
      here: 'შენ აქ ხარ',
      empty: 'ამ შედეგებში რუკაზე მონიშნული ობიექტები არ არის.',
      expired: 'ძიების ვადა ამოიწურა. ბოტში ისევ აირჩიე „ჩემთან ახლოს“.',
      unauthorized: 'რუკა ბოტში „ჩემთან ახლოს“ ძიებიდან გახსენი.',
      unavailable: 'ობიექტები ვერ ჩაიტვირთა. რუკა ხელახლა გახსენი.',
      cityMissing: 'ქალაქი ვერ მოიძებნა. ბოტში სხვა ქალაქი აირჩიე.',
      missing: 'რუკა ბოტში ქალაქის სიიდან ან „ჩემთან ახლოს“ ძიებიდან გახსენი.',
      route: 'ფეხით მარშრუტი', card: 'ბოტში გახსნა', unrated: 'ჯერ შეფასება არ აქვს',
      uncertain: 'უცნობია, არის თუ არა შაურმა მენიუში', straight: 'პირდაპირი მანძილი', metres: 'მ', kilometres: 'კმ',
      rate: 'შეფასება', myRating: 'ჩემი შეფასება: ★ {score}', saving: 'ინახება…', ratingSaved: '✓ შენახულია',
      deleting: 'იშლება…', ratingDeleted: '✓ შეფასება წაიშალა',
      rateAuth: 'სესია ამოიწურა. გახსენი რუკა თავიდან ბოტიდან.', rateMissing: 'ობიექტი ვერ მოიძებნა.',
      rateLimit: 'დღიური შეფასებების ლიმიტი ამოიწურა.', rateUnavailable: 'შეფასების შენახვა ვერ მოხერხდა. სცადე კიდევ ერთხელ.',
    },
  }[lang]

  const score = new Intl.NumberFormat(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 })
  const count = new Intl.NumberFormat(lang)
  const kilometres = new Intl.NumberFormat(lang, { maximumFractionDigits: 1 })
  const formatDistance = m => m < 1000
    ? count.format(m) + ' ' + text.metres
    : kilometres.format(m / 1000) + ' ' + text.kilometres
  const status = $('status')
  const stage = $('stage')
  const filter = $('filter')
  const sortButton = $('sort')
  const rateStarButtons = [...$('rate-stars').querySelectorAll('.rate-star')]
  const placeRefs = new Map()
  const launchInitData = new URLSearchParams(location.hash.slice(1)).get('tgWebAppData') || ''
  const getInitData = () => telegram()?.initData || launchInitData || ''
  let map
  let position
  let chosen
  let botUsername = ''
  let hideUncertain = false
  let ratingInFlight = false
  let pinnedPlaces = []
  let unpinnedPlaces = []
  let sortIndex = 0
  let sortModes = nearby ? ['distance', 'rating', 'reviews'] : ['rating', 'reviews']
  const sortLabels = { distance: text.sortDistance, rating: text.sortRating, reviews: text.sortReviews }
  const countOf = place => place.count || 0
  const scoreOf = place => countOf(place) ? place.score : 0
  const comparators = {
    distance: (a, b) => (a.distance_m ?? Infinity) - (b.distance_m ?? Infinity),
    rating: (a, b) => scoreOf(b) - scoreOf(a) || countOf(b) - countOf(a),
    reviews: (a, b) => countOf(b) - countOf(a) || scoreOf(b) - scoreOf(a),
  }

  document.documentElement.lang = lang
  document.title = text.title
  $('title').textContent = text.title
  $('map').setAttribute('aria-label', text.title)
  $('route').textContent = text.route
  $('card').textContent = text.card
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
    if (chosen) select(chosen)
  }

  if (telegram()) connectTelegram()
  else document.querySelector('script[src^="https://telegram.org/"]').addEventListener('load', connectTelegram, { once: true })

  function setStatus(value) {
    status.textContent = value
    status.hidden = !value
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

  function rating(place) {
    return place.count > 0 && Number.isInteger(place.score) && place.score >= 10 && place.score <= 50
      ? '★ ' + score.format(place.score / 10)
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

  function setRateDisabled(disabled) {
    for (const button of rateStarButtons) button.disabled = disabled
  }

  function select(place, focus = false) {
    const samePlace = chosen?.id === place.id
    chosen = place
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
    const scoreDisplay = rating(place)
    const values = [scoreDisplay ? scoreDisplay + ' (' + count.format(place.count) + ')' : text.unrated]
    if (pinned && Number.isFinite(place.distance_m)) values.push(formatDistance(place.distance_m) + ' ' + text.straight)
    $('place-stats').textContent = values.join(' · ')
    const notes = []
    if (place.uncertain) notes.push(text.uncertain)
    if (!pinned) notes.push(botUsername ? text.noPinNote : text.unpinnedHeading)
    $('place-status').hidden = !notes.length
    $('place-status').textContent = notes.join(' · ')
    const canRate = Boolean(getInitData())
    $('rate-box').hidden = !canRate
    if (canRate) {
      const hasMyScore = Number.isInteger(place.my_score) && place.my_score > 0
      $('rate-label').textContent = hasMyScore
        ? text.myRating.replace('{score}', score.format(place.my_score / 10))
        : text.rate
      for (const button of rateStarButtons) {
        button.setAttribute('aria-pressed', String(hasMyScore && place.my_score === Number(button.dataset.score)))
      }
      if (!samePlace) {
        $('rate-feedback').dataset.state = ''
        $('rate-feedback').textContent = ''
      }
    }
    $('route').hidden = !pinned
    if (pinned) {
      const route = new URL('https://www.google.com/maps/dir/')
      route.search = new URLSearchParams({ api: '1', destination: place.lat + ',' + place.lon, travelmode: 'walking' })
      $('route').href = route
    } else {
      $('route').removeAttribute('href')
    }
    $('card').hidden = !botUsername
    $('card').classList.toggle('primary', !pinned)
    $('route').parentElement.hidden = !pinned && !botUsername
    if (botUsername) $('card').href = 'https://t.me/' + botUsername + '?start=p_' + place.id
    if (focus) $('place-name').focus({ preventScroll: false })
  }

  for (const [id, method] of [['route', 'openLink'], ['card', 'openTelegramLink'], ['osm-license', 'openLink']]) {
    $(id).addEventListener('click', event => {
      const app = telegram()
      if (!$(id).href || !app?.initData || typeof app[method] !== 'function') return
      app[method]($(id).href)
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
      ? text.listWithUnpinned.replace('{total}', count.format(total)).replace('{unpinned}', count.format(unpinnedCount))
      : text.list + ' (' + count.format(total) + ')'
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
      const next = pinnedPlaces.concat(unpinnedPlaces).find(shown)
      if (next) select(next)
    }
  }

  function sortList() {
    const order = sortIndex ? comparators[sortModes[sortIndex]] : () => 0
    $('sort-label').textContent = sortLabels[sortModes[sortIndex]]
    for (const [items, container] of [[pinnedPlaces, $('pinned-list')], [unpinnedPlaces, $('unpinned-list')]]) {
      for (const place of [...items].sort(order)) {
        const ref = placeRefs.get(place.id)
        if (ref) container.append(ref.listButton.parentElement)
      }
    }
  }

  async function sendRating(place, starScore) {
    const initData = getInitData()
    if (!initData || ratingInFlight) return
    const removing = starScore === 0
    ratingInFlight = true
    setRateDisabled(true)
    const feedback = $('rate-feedback')
    feedback.dataset.state = ''
    feedback.textContent = removing ? text.deleting : text.saving
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)
    try {
      const endpoint = new URL('./api/rate', location.href)
      const options = {
        method: removing ? 'DELETE' : 'POST',
        mode: 'same-origin',
        cache: 'no-store',
        credentials: 'omit',
        headers: { 'X-Telegram-Init-Data': initData },
        signal: controller.signal,
      }
      if (removing) {
        endpoint.search = new URLSearchParams({ place_id: place.id })
      } else {
        options.headers['Content-Type'] = 'application/json'
        options.body = JSON.stringify({ place_id: place.id, score: starScore })
      }
      const response = await fetch(endpoint, options)
      if (!response.ok) {
        if (chosen?.id === place.id) {
          feedback.dataset.state = 'error'
          feedback.textContent = ({ 401: text.rateAuth, 404: text.rateMissing, 429: text.rateLimit })[response.status] || text.rateUnavailable
        }
        return
      }
      const updated = await response.json()
      if (Number.isInteger(updated?.score)) place.score = updated.score
      if (Number.isInteger(updated?.count)) place.count = updated.count
      place.my_score = Number.isInteger(updated?.my_score) ? updated.my_score : 0
      if (typeof updated?.uncertain === 'boolean') place.uncertain = updated.uncertain
      const ref = placeRefs.get(place.id)
      if (ref) {
        ref.listRange.textContent = formatRangeText(place, hasCoordinates(place))
        if (ref.pin) updatePin(ref.pin, place)
      }
      applyFilter()
      sortList()
      if (chosen?.id === place.id) {
        select(place)
        feedback.dataset.state = 'saved'
        feedback.textContent = removing ? text.ratingDeleted : text.ratingSaved
      }
    } catch {
      if (chosen?.id === place.id) {
        feedback.dataset.state = 'error'
        feedback.textContent = text.rateUnavailable
      }
    } finally {
      clearTimeout(timeout)
      ratingInFlight = false
      setRateDisabled(false)
    }
  }

  $('rate-stars').addEventListener('click', event => {
    const button = event.target.closest('.rate-star')
    if (!button || !chosen || ratingInFlight) return
    const starScore = Number(button.dataset.score)
    if (!Number.isInteger(starScore) || starScore < 10 || starScore > 50) return
    sendRating(chosen, chosen.my_score === starScore ? 0 : starScore)
  })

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
      const nearbyPlaces = nearby ? places.filter(place => Number.isFinite(place.distance_m)) : []
      for (const place of nearbyPlaces.length ? nearbyPlaces : places) {
        bounds.extend([place.lon, place.lat])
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
      select(chosen)
      applyFilter()

      const showMap = event => {
        if (event.sourceId !== 'openmaptiles' || !event.coord) return
        map.off('sourcedata', showMap)
        clearTimeout(timer)
        stage.classList.add('ready')
        showPosition()
        setStatus('')
        map.resize()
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
    if (updatedDistance && chosen && hasCoordinates(chosen)) select(chosen)
  }

  function showPosition() {
    const activeMap = map
    const done = value => {
      if (activeMap !== map || !map || !value || !coordinate(value.latitude, value.longitude)) return
      applyUserLocation(value)
      const point = [value.longitude, value.latitude]
      if (!map.getBounds().contains(point)) return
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
    const manager = telegram()?.LocationManager
    if (telegram()?.isVersionAtLeast?.('8.0') && manager) {
      manager.init(() => manager.isLocationAvailable
        ? manager.getLocation(done)
        : done(null))
    } else if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(result => done(result.coords), () => done(null), { timeout: 8000 })
    }
  }

  async function loadPlaces() {
    if (Boolean(city) === Boolean(nearby)) {
      setStatus(text.missing)
      return
    }
    setStatus(text.loading)
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)
    try {
      const endpoint = new URL('./api/places', location.href)
      endpoint.search = nearby ? new URLSearchParams({ nearby }) : new URLSearchParams({ city })
      const initData = getInitData()
      const response = await fetch(endpoint, {
        mode: 'same-origin',
        cache: 'no-store',
        credentials: 'omit',
        headers: initData ? { 'X-Telegram-Init-Data': initData } : {},
        signal: controller.signal,
      })
      if (!response.ok) {
        setStatus(({ 401: text.unauthorized, 404: text.cityMissing, 410: text.expired })[response.status] || text.unavailable)
        return
      }
      const data = await response.json()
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
      const summaryParts = []
      if (typeof data.city === 'string' && data.city) summaryParts.push(data.city)
      if (pinned.length && unpinned.length) summaryParts.push(text.unpinnedSummary.replace('{n}', count.format(unpinned.length)))
      if (summaryParts.length) {
        $('summary').textContent = summaryParts.join(' · ')
        $('summary').hidden = false
      }
      if (typeof data.bot_username === 'string' && /^[a-z0-9_]{5,32}$/i.test(data.bot_username)) botUsername = data.bot_username
      pinnedPlaces = pinned
      unpinnedPlaces = unpinned
      visibleList(pinned, unpinned)
      sortList()
      filter.hidden = !pinned.concat(unpinned).some(place => place.uncertain)
      select(pinned[0] || unpinned[0])
      $('places').hidden = false
      if (!pinned.length) {
        setStatus(text.empty)
        return
      }
      setStatus(text.mapLoading)
      loadMap(pinned)
    } catch {
      setStatus(text.unavailable)
    } finally {
      clearTimeout(timeout)
    }
  }

  loadPlaces()
})()
