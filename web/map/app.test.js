const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const appPath = path.join(__dirname, 'app.js')

const expandScript = fs.readFileSync(path.join(__dirname, 'telegram-expand.js'), 'utf8')

test('map requests Telegram expansion before loading its main script', () => {
  const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8')
  assert.deepEqual([...html.matchAll(/<script src="([^"]+)" defer><\/script>/g)].map(match => match[1]), [
    'https://telegram.org/js/telegram-web-app.js?65', './telegram-expand.js', './workspace.js', './app.js',
  ])

  let expands = 0
  const expand = () => { expands++ }
  for (const [app, expected] of [
    [{ platform: 'ios', expand }, 1],
    [{ initData: 'fixture', expand }, 1],
    [{ platform: 'web', isExpanded: true, expand }, 1],
    [{ platform: 'unknown', expand }, 0],
    [undefined, 0],
    [{ platform: 'android' }, 0],
    [{ platform: 'android', expand() { throw new Error('Unavailable') } }, 0],
  ]) {
    expands = 0
    vm.runInNewContext(expandScript, { window: app ? { Telegram: { WebApp: app } } : {} })
    assert.equal(expands, expected)
  }
})

test('map disables Telegram sheet swipes early when supported', () => {
  for (const [platform, supported, expected] of [
    ['ios', true, ['expand', '7.7', 'disable']],
    ['android', false, ['expand', '7.7']],
    ['unknown', true, []],
  ]) {
    const calls = []
    const app = {
      platform,
      expand() { calls.push('expand') },
      isVersionAtLeast(version) { calls.push(version); return supported },
      disableVerticalSwipes() { calls.push('disable') },
    }
    vm.runInNewContext(expandScript, { window: { Telegram: { WebApp: app } } })
    assert.deepEqual(calls, expected)
  }
})

function element(id = '') {
  const attributes = new Map()
  const node = {
    id,
    textContent: '',
    hidden: false,
    value: '',
    options: [],
    children: [],
    style: {},
    dataset: {},
    listeners: {},
    classList: { add() {}, remove() {}, toggle() {}, contains() { return false } },
    setAttribute(name, value) { attributes.set(name, String(value)) },
    getAttribute(name) { return attributes.get(name) ?? null },
    removeAttribute(name) { attributes.delete(name) },
    append(...nodes) {
      for (const child of nodes) {
        if (child.parentElement) child.parentElement.children = child.parentElement.children.filter(item => item !== child)
        child.parentElement = this
        this.children.push(child)
      }
    },
    appendChild(node) { this.append(node); return node },
    remove() {},
    addEventListener(type, fn) { this.listeners[type] = fn },
    removeEventListener() {},
    click() {
      if (typeof this.onclick === 'function') this.onclick()
      if (typeof this.listeners.click === 'function') return this.listeners.click()
    },
    closest(selector) {
      if (selector === this.tagName?.toLowerCase()) return this
      return this.parentElement?.closest(selector) ?? null
    },
    querySelector(selector) {
      if (!selector.startsWith('.')) return null
      for (const child of this.children) {
        if (child.className?.split(' ').includes(selector.slice(1))) return child
        const match = child.querySelector(selector)
        if (match) return match
      }
      return null
    },
    querySelectorAll() { return [] },
    focus() {},
    setPointerCapture() {},
    scrollIntoView() {},
    getBoundingClientRect() { return { top: 0, left: 0, width: 0, height: 0 } },
  }
  return node
}

function loadApp(search = '?view=discover', {
  placeDetail = null, dishStatus = 200, reducedMotion = false, discoverPlaces = [],
  saveDiscoverVote = Promise.resolve(), decodeDiscoverAnimation = Promise.resolve(), swipeStorage, userID,
  initData = '', geolocation, nearbyPlaces = [], cityPlaces = {}, preferred, workspaceFactory, backTrace, hapticTrace,
} = {}) {
  const elements = new Map()
  const requests = []
  const calls = []
  const navigation = []
  const getElement = id => {
    if (!elements.has(id)) elements.set(id, element(id))
    return elements.get(id)
  }
  const document = {
    title: '',
    activeElement: element(),
    documentElement: element('html'),
    body: element('body'),
    getElementById: getElement,
    createElement: tag => Object.assign(element(), { tagName: tag.toUpperCase() }),
    createElementNS: () => element(),
    querySelector: () => element(),
    querySelectorAll: () => [],
    listeners: {},
    addEventListener(name, handler) { this.listeners[name] = handler },
    removeEventListener() {},
  }
  const app = {
    initData,
    initDataUnsafe: { user: { language_code: 'ru', id: userID } },
    version: '7.0',
    platform: 'android',
    ready() {},
    expand() {},
    onEvent() {},
    offEvent() {},
    sendData() {},
    close() {},
    BackButton: { show() { backTrace?.push(true) }, hide() { backTrace?.push(false) }, onClick() {}, offClick() {} },
    HapticFeedback: { impactOccurred() {}, selectionChanged() { hapticTrace?.push('selection') } },
  }
  const context = {
    console,
    setTimeout,
    clearTimeout,
    confirm: () => true,
    URL,
    URLSearchParams,
    AbortController,
    MutationObserver: class { observe() {} disconnect() {} },
    Image: class {
      set src(value) {
        calls.push({ url: value, method: 'GET' })
        this.onload?.()
      }
      decode() { return decodeDiscoverAnimation }
      remove() { document.body.children = document.body.children.filter(node => node !== this) }
    },
    document,
    location: {
      href: 'https://example.test/shavometr/map/' + search,
      search,
      hash: '',
      assign(url) { navigation.push(url) },
    },
    history: { replaceState() {}, pushState() {} },
    navigator: { language: 'ru', geolocation },
    window: {
      Telegram: { WebApp: app },
      createShavWorkspace: workspaceFactory,
      addEventListener() {},
      removeEventListener() {},
      scrollTo() {},
      scrollY: 0,
      matchMedia: () => ({ matches: reducedMotion }),
      visualViewport: null,
      localStorage: swipeStorage,
    },
    matchMedia: () => ({ matches: false }),
    requestAnimationFrame: fn => setTimeout(fn, 0),
    fetch: async (endpoint, options = {}) => {
      const url = String(endpoint)
      requests.push(url)
      calls.push({ url, method: options.method || 'GET', body: options.body, headers: options.headers })
      let payload
      if (url.endsWith('/api/place-like')) await saveDiscoverVote
      if (placeDetail && url.includes('/api/place?')) {
        payload = placeDetail
      } else if (url.endsWith('/api/nearby')) {
        payload = { places: nearbyPlaces }
      } else if (url.endsWith('/api/cities')) {
        payload = { preferred }
      } else if (url.includes('/api/places?city=')) {
        payload = { places: cityPlaces[new URL(url).searchParams.get('city')] || [] }
      } else if (url.endsWith('/api/dishes')) {
        return { ok: dishStatus === 200, status: dishStatus, json: async () => ({ dish_id: 7, dishes: [] }) }
      } else if (url.includes('/api/discover/likes/top')) {
        payload = [{ id: 2, name: 'Глобальный', city_name: 'Тбилиси', likes: 5, dislikes: 1 }]
      } else if (url.includes('/api/discover/likes')) {
        payload = [{ id: 1, name: 'Личный', city_name: 'Тбилиси', likes: 3, dislikes: 0 }]
      } else if (url.includes('/api/discover')) {
        payload = { places: url.includes('exclude=') ? [] : discoverPlaces }
      } else {
        payload = { ok: true }
      }
      return { ok: true, status: 200, json: async () => payload }
    },
  }
  context.window.window = context.window
  context.globalThis = context
  vm.runInNewContext(fs.readFileSync(appPath, 'utf8'), context, { filename: appPath })
  return { elements, getElement, requests, calls, document, navigation }
}

const settle = () => new Promise(resolve => setTimeout(resolve, 0))

test('док начинается с Добавить, но главный вход открывает Рядом, а Мэтч не показывает Назад', () => {
  const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8')
  assert.deepEqual([...html.matchAll(/<button type="button" data-view="([^"]+)"/g)].map(match => match[1]), [
    'add', 'nearby', 'discover', 'profile',
  ])
  const selected = []
  const workspaceFactory = () => ({ show(view) { selected.push(view) } })
  loadApp('', { initData: 'signed', workspaceFactory })
  loadApp('?mode=nearby', { initData: 'signed', workspaceFactory })
  const backTrace = []
  loadApp('?view=discover', { initData: 'signed', workspaceFactory, backTrace })
  assert.deepEqual(selected, ['nearby', 'nearby', 'discover'])
  assert.deepEqual(backTrace, [false])
})


test('переход из Мэтча в Рядом запрашивает геопозицию один раз и не перезапускает колоду', async () => {
  let tab
  let geoCalls = 0
  const { document, calls } = loadApp('?view=discover&city=1', {
    initData: 'signed-by-telegram',
    nearbyPlaces: [{ id: 2, name: 'Шаурма рядом' }],
    geolocation: { getCurrentPosition(ok) { geoCalls++; ok({ coords: { latitude: 41, longitude: 44 } }) } },
    workspaceFactory: ({ selectView }) => {
      tab = selectView
      return { show() {} }
    },
  })
  await settle()
  assert.equal(document.body.dataset.workspace, 'discover')
  assert.equal(geoCalls, 0)
  tab('nearby')
  for (let i = 0; i < 5 && !geoCalls; i++) await settle()
  assert.equal(geoCalls, 1)
  tab('discover')
  tab('nearby')
  await settle()
  assert.equal(geoCalls, 1)
  assert.equal(calls.filter(call => call.url.includes('/api/discover?')).length, 1)
})


test('стартовый кадр не растягивается из-за далёкой точки и не меняет каталог', () => {
  let frame
  loadApp('?view=add', { initData: 'signed', workspaceFactory: options => { frame = options.cityMapFrame; return { show() {} } } })
  class Bounds {
    points = []
    extend(point) { this.points.push(point) }
  }
  const gl = { LngLatBounds: Bounds }
  const places = [
    { lat: 55.75, lon: 37.62 }, { lat: 55.74, lon: 37.63 }, { lat: 55.76, lon: 37.61 },
    { lat: 55.73, lon: 37.64 }, { lat: 55.383, lon: 37.41 }, { lat: null, lon: null },
  ]
  const city = frame(gl, places)
  assert.deepEqual([...city.options.center], [37.62, 55.74])
  assert.equal(city.options.zoom, 10.25)
  let cameraZoom = 9
  let jumps = 0
  const map = {
    getContainer: () => ({ clientWidth: 320, clientHeight: 300 }),
    cameraForBounds(bounds, { padding, maxZoom }) {
      assert.equal(padding, 30)
      assert.equal(maxZoom, 13)
      assert.equal(bounds.points.length, 4)
      assert.ok(bounds.points.every(([, lat]) => lat > 55.7))
      return { zoom: cameraZoom }
    },
    jumpTo() { jumps++ },
  }
  city.fit(map)
  assert.equal(jumps, 0)
  cameraZoom = 12
  city.fit(map)
  assert.equal(jumps, 1)
  assert.equal(places.length, 6)
  assert.equal(frame(gl, [{ lat: null, lon: null }, { lat: 91, lon: 40 }]), null)
})

test('Рядом при открытии и переходе из другой вкладки отдаёт приоритет сохранённому городу', async () => {
  for (const entry of ['', '?mode=nearby', '?view=add']) {
    let choose
    let geolocationCalls = 0
    const { calls, getElement } = loadApp(entry, {
      initData: 'signed',
      preferred: { id: 10, name: 'Батуми' },
      cityPlaces: { 10: [{ id: 2, name: 'Шаурма в Батуми' }] },
      geolocation: { getCurrentPosition() { geolocationCalls++ } },
      workspaceFactory: ({ selectView }) => {
        choose = selectView
        return { show() {} }
      },
    })
    if (entry === '?view=add') choose('nearby')
    await settle()
    await settle()
    assert.equal(geolocationCalls, 0)
    assert(calls.some(call => call.url.endsWith('/api/cities')))
    assert(calls.some(call => call.url.includes('/api/places?city=10')))
    assert.equal(calls.some(call => call.url.endsWith('/api/nearby')), false)
    assert.equal(getElement('retry-location').textContent, 'Моё местоположение')
    choose('discover')
    choose('nearby')
    await settle()
    assert.equal(geolocationCalls, 0)
  }
})

test('после смены города Рядом показывает его без GPS, а кнопка геопоиска возвращает местную выдачу', async () => {
  let workspace
  let geoCalls = 0
  const { getElement, calls } = loadApp('?view=profile', {
    initData: 'signed',
    geolocation: { getCurrentPosition(resolve) { geoCalls++; resolve({ coords: { latitude: 41, longitude: 44 } }) } },
    workspaceFactory: options => { workspace = options; return { show() {} } },
    nearbyPlaces: [{ id: 2, name: 'Рядом со мной' }],
  })
  workspace.onCitySaved({ id: 10, name: 'Батуми' })
  assert.equal(calls.some(call => call.url.includes('/api/places?')), false)
  workspace.selectView('nearby')
  await settle()
  assert.equal(calls.filter(call => call.url.includes('/api/places?city=10')).length, 1)
  assert.match(getElement('status').textContent, /Батуми/)
  assert.equal(geoCalls, 0)
  await getElement('retry-location').click()
  assert.equal(geoCalls, 1)
  const nearby = calls.find(call => call.url.endsWith('/api/nearby'))
  assert.deepEqual(JSON.parse(nearby.body), { lat: 41, lon: 44, keep_city: true })
  assert.equal(calls.some(call => call.url.endsWith('/api/city')), false)
})

test('кнопка сортировки в Рядом перебирает режимы и запрашивает геопозицию только для расстояния', async () => {
  let allowLocation = false
  let locationCalls = 0
  const hapticTrace = []
  const { getElement, calls } = loadApp('?mode=nearby', {
    initData: 'signed',
    hapticTrace,
    preferred: { id: 10, name: 'Батуми' },
    cityPlaces: { 10: [
      { id: 2, name: 'Дальняя', lat: 41.12, lon: 44.12, likes: 8, count: 1 },
      { id: 3, name: 'Ближняя', lat: 41.01, lon: 44.01, likes: 1, count: 9 },
    ] },
    geolocation: { getCurrentPosition(resolve, reject) {
      locationCalls++
      assert.match(getElement('sort-status').textContent, /ближайшие места первыми/)
      if (allowLocation) resolve({ coords: { latitude: 41, longitude: 44 } })
      else reject()
    } },
  })
  await settle()
  const button = getElement('sort-order')
  const label = () => getElement('sort-label').textContent
  const names = () => getElement('pinned-list').children.map(item => item.querySelector('.list-name').textContent)
  assert.equal(label(), 'Мэтчи')
  assert.deepEqual(names(), ['Дальняя', 'Ближняя'])
  assert.equal(locationCalls, 0)
  await button.click()
  assert.equal(label(), 'Оценки')
  assert.equal(locationCalls, 0)
  assert.deepEqual(names(), ['Ближняя', 'Дальняя'])
  await button.click()
  assert.equal(label(), 'Мэтчи')
  assert.match(getElement('sort-status').textContent, /геопозиция недоступна/i)
  allowLocation = true
  await button.click()
  assert.equal(label(), 'Оценки')
  await button.click()
  assert.equal(label(), 'Расстояние')
  assert.deepEqual(names(), ['Ближняя', 'Дальняя'])
  await button.click()
  assert.equal(label(), 'Мэтчи')
  assert.deepEqual(names(), ['Дальняя', 'Ближняя'])
  await button.click()
  await button.click()
  assert.equal(label(), 'Расстояние')
  assert.equal(locationCalls, 2)
  assert.equal(hapticTrace.length, 7)
  assert.equal(calls.some(call => call.url.endsWith('/api/nearby') || call.url.endsWith('/api/city')), false)
})

test('Рядом по умолчанию показывает ближайшие места, если расстояния уже доступны', async () => {
  const { getElement } = loadApp('?mode=nearby', {
    initData: 'signed',
    preferred: { id: 10, name: 'Батуми' },
    cityPlaces: { 10: [
      { id: 2, name: 'Дальняя', lat: 41.12, lon: 44.12, distance_m: 800, likes: 8 },
      { id: 3, name: 'Ближняя', lat: 41.01, lon: 44.01, distance_m: 300, likes: 1 },
    ] },
  })
  await settle()
  assert.equal(getElement('sort-label').textContent, 'Расстояние')
  assert.equal(getElement('pinned-list').querySelector('.list-name').textContent, 'Ближняя')
})

test('смена языка сохраняет открытую вкладку и не теряет выбранный город', async () => {
  let workspace
  const { navigation } = loadApp('?view=add&lang=ru', {
    initData: 'signed',
    workspaceFactory: options => { workspace = options; return { show() {} } },
  })
  workspace.reloadLanguage('en')
  let url = new URL(navigation.at(-1))
  assert.equal(url.searchParams.get('view'), 'add')
  assert.equal(url.searchParams.get('lang'), 'en')
  workspace.onCitySaved({ id: 10, name: 'Батуми' })
  workspace.selectView('nearby')
  await settle()
  workspace.reloadLanguage('ka')
  url = new URL(navigation.at(-1))
  assert.equal(url.searchParams.get('view'), null)
  assert.equal(url.searchParams.get('city'), '10')
  assert.equal(url.searchParams.get('lang'), 'ka')
})

test('основная кнопка объясняет цель запроса и запускает геопоиск без промежуточного нажатия', async () => {
  let prompted = 0
  const geolocation = { getCurrentPosition(resolve) {
    prompted++
    resolve({ coords: { latitude: 41.7, longitude: 44.8 } })
  } }
  const { getElement, calls } = loadApp('', { initData: 'signed-by-telegram', geolocation,
    nearbyPlaces: [{ id: 10, name: 'Тестовая шаурма', lat: null, lon: null }] })
  assert.equal(prompted, 0)
  assert.equal(getElement('nearby-actions').hidden, true)
  assert.match(getElement('status').textContent, /Загружаю/)
  assert.ok(!calls.some(x => x.url.endsWith('/api/nearby')))
  for (let i = 0; i < 6 && !prompted; i++) await settle()
  assert.equal(prompted, 1)
  const search = calls.find(x => x.url.endsWith('/api/nearby'))
  assert.equal(search.method, 'POST')
  assert.equal(search.headers['X-Telegram-Init-Data'], 'signed-by-telegram')
  assert.deepEqual(JSON.parse(search.body), { lat: 41.7, lon: 44.8 })
  assert.equal(getElement('places').hidden, false)
  assert.equal(getElement('nearby-actions').hidden, true)
})

test('без разрешения или без сессии можно выбрать город, координаты не отправляются', async () => {
  let prompted = 0
  const geolocation = { getCurrentPosition(_resolve, reject) { prompted++; reject() } }
  const outside = loadApp('', { geolocation })
  assert.equal(outside.getElement('retry-location').hidden, true)
  assert.match(outside.getElement('status').textContent, /Открой панель из Telegram/)
  assert.equal(prompted, 0)
  const oldLink = loadApp('?mode=nearby&t=fixture', { geolocation })
  for (let i = 0; i < 6 && !prompted; i++) await settle()
  assert.equal(prompted, 1)
  assert.equal(oldLink.getElement('retry-location').textContent, 'Повторить')
  await oldLink.getElement('retry-location').click()
  assert.equal(prompted, 2)
  assert.ok(!oldLink.calls.some(x => x.url.endsWith('/api/nearby')))
  assert.match(oldLink.getElement('nearby-city').textContent, /Выбрать город/)
  assert.equal(oldLink.getElement('nearby-actions').hidden, false)
})

test('прямая ссылка города не подменяется геопоиском', async () => {
  let prompted = 0
  const geolocation = { getCurrentPosition() { prompted++ } }
  const { requests, getElement } = loadApp('?city=1', { initData: 'signed-by-telegram', geolocation })
  await settle()
  assert.ok(requests.some(x => x.endsWith('/api/places?city=1')))
  assert.equal(getElement('nearby-actions').hidden, true)
  assert.equal(prompted, 0)
})


test('в пустой колоде Мэтча анимация сменяется стоп-кадром в фоне', async () => {
  const { getElement, document } = loadApp('?view=discover&t=fixture')
  await settle()
  const cat = getElement('discover-deck').querySelector('.discover-cat')
  assert.equal(getElement('discover-deck').querySelector('.discover-empty-title').textContent, 'Пока нет карточек')
  assert.equal(cat.getAttribute('src'), './match-cat-loop.webp')
  document.hidden = true
  document.listeners.visibilitychange()
  assert.equal(cat.getAttribute('src'), './match-cat.webp')
  document.hidden = false
  document.listeners.visibilitychange()
  await settle()
  assert.equal(cat.getAttribute('src'), './match-cat-loop.webp')
})

test('после последней карточки кот появляется до ответа на голосование', async () => {
  let saved
  let decoded
  const { getElement, calls } = loadApp('?view=discover&t=fixture', {
    discoverPlaces: [{ id: 1, name: 'Шаурма' }],
    saveDiscoverVote: new Promise(resolve => { saved = resolve }),
    decodeDiscoverAnimation: new Promise(resolve => { decoded = resolve }),
  })
  await settle()
  const deck = getElement('discover-deck')
  assert.equal(deck.querySelector('.discover-empty-title'), null)
  assert.ok(calls.some(call => call.url === './match-cat-loop.webp'))
  getElement('discover-nope').click()
  await new Promise(resolve => setTimeout(resolve, 320))
  assert.equal(deck.querySelector('.discover-empty-title').textContent, 'Ты пролистал все карточки')
  const cat = deck.querySelector('.discover-cat')
  assert.equal(cat.getAttribute('src'), './match-cat.webp')
  assert.ok(!calls.some(call => call.url.includes('exclude=')))
  saved()
  decoded()
  await settle()
  assert.equal(cat.getAttribute('src'), './match-cat-loop.webp')
})

test('подсказку Мэтча выключает только успешно сохранённый свайп этого пользователя', async () => {
  const state = new Map()
  const swipeStorage = { getItem: key => state.get(key), setItem: (key, value) => state.set(key, value) }
  const deck = { discoverPlaces: [{ id: 11, name: 'Шаурма' }, { id: 12, name: 'Вторая' }], reducedMotion: true, swipeStorage, userID: 42 }
  const hint = app => app.getElement('discover-deck').querySelector('.discover-card')?.querySelector('.discover-swipe-hint')
  const buttonApp = loadApp('?view=discover&t=fixture', deck)
  await settle()
  const firstCard = buttonApp.getElement('discover-deck').querySelector('.discover-card')
  assert.deepEqual(firstCard.children.slice(0, 2).map(node => node.className), ['discover-place', 'discover-swipe-hint'])
  assert.equal(hint(buttonApp).hidden, false)
  assert.equal(buttonApp.getElement('discover-deck').children[1].querySelector('.discover-swipe-hint'), null)
  buttonApp.getElement('discover-like').click()
  await settle()
  assert.equal(hint(buttonApp).hidden, false)
  assert.equal(state.size, 0)

  const gestureApp = loadApp('?view=discover&t=fixture', deck)
  await settle()
  const card = gestureApp.getElement('discover-deck').querySelector('.discover-card')
  card.offsetWidth = 300
  const swipe = (clientX, clientY) => {
    card.listeners.pointerdown({ pointerId: 1, clientX: 0, clientY: 0 })
    card.listeners.pointerup({ pointerId: 1, clientX, clientY })
  }
  swipe(110, 140)
  swipe(5, 1)
  assert.equal(gestureApp.calls.some(call => call.url.endsWith('/place-like')), false)
  swipe(135, 10)
  await settle()
  assert.equal(hint(gestureApp).hidden, true)
  assert.equal(state.get('shavometr:discover-swipe:v1:42'), '1')
  const reopened = loadApp('?view=discover&t=fixture', deck)
  const other = loadApp('?view=discover&t=fixture', { ...deck, userID: 43 })
  await settle()
  assert.equal(hint(reopened), null)
  assert.equal(hint(other).hidden, false)
})

test('при уменьшенном движении Мэтч показывает стоп-кадр', async () => {
  const { getElement } = loadApp('?view=discover&t=fixture', { reducedMotion: true })
  await settle()
  const cat = getElement('discover-deck').querySelector('.discover-cat')
  assert.equal(cat.getAttribute('src'), './match-cat.webp')
})

test('стикер загружается только после успешного добавления блюда', async () => {
  for (const dishStatus of [200, 400]) {
    const placeDetail = { place: { id: 1, name: 'Шаурма' }, dishes: [], reviews: [] }
    const { getElement, calls, document } = loadApp('?place=1&t=fixture', { placeDetail, dishStatus })
    await settle()
    getElement('dish-name-input').value = 'Классическая'
    await getElement('add-dish-form').listeners.submit({ preventDefault() {} })
    assert.ok(calls.some(call => call.method === 'POST' && call.url.endsWith('/api/dishes')))
    assert.equal(calls.some(call => call.url === './dish-added.webp'), dishStatus === 200)
    assert.equal(document.body.children.some(node => node.className === 'feedback-sticker'), dishStatus === 200)
  }
})

test('после сохранения появляется стикер для диапазона оценки', async () => {
  for (const [score, sticker] of [
    [10, './low-rating.webp'], [12, './low-rating.webp'], [13, null],
    [27, null], [28, './mid-rating.webp'], [30, './mid-rating.webp'],
    [32, './mid-rating.webp'], [33, null], [49, null], [50, './top-rating.webp'],
  ]) {
    const place = { id: 1, name: 'Шаурма', my_score: score === 50 ? 40 : 0 }
    const { getElement, calls } = loadApp('?place=1&t=fixture', { placeDetail: { place, reviews: [], dishes: [] } })
    await settle()
    const rater = getElement('place-rate-slot').children.find(node => node.className === 'rater')
    const slider = rater.children.find(node => node.className === 'arc-gauge').children[0]
    slider.listeners.keydown({ key: 'Home', preventDefault() {} })
    for (let step = 10; step < score; step++) {
      slider.listeners.keydown({ key: 'ArrowRight', preventDefault() {} })
    }
    const save = rater.children.find(node => node.className === 'rater-actions').children[0]
    await save.click()
    assert.ok(calls.some(call => call.method === 'POST' && call.url.endsWith('/api/rate')))
    assert.deepEqual(calls.filter(call => call.url.endsWith('-rating.webp')).map(call => call.url), sticker ? [sticker] : [])
  }
})

test('личный рейтинг по лайкам открывается сразу', async () => {
  const { getElement, requests } = loadApp()
  await settle()
  assert.equal(getElement('discover-rank-title').textContent, 'Сердца и приговоры:')
  const rank = getElement('discover-rank')
  assert.equal(rank.value, 'personal')
  assert.equal(rank.children.length, 2)
  assert.deepEqual(rank.children.map(o => o.textContent), ['Мои реакции', 'Общий топ'])
  const panel = getElement('discover-personal-panel')
  assert.notEqual(panel.textContent, 'Не удалось загрузить подборку. Попробуй еще раз.')
  const row = panel.children[0].children[0]
  assert.equal(row.children[0].textContent, 'Личный')
  assert.equal(row.children[1].children[0].textContent, '❤️')
  assert.equal(row.children[1].children[1].textContent, '3')
  assert.equal(row.children[2].children[1].textContent, '')
  assert.ok(!row.children.some(cell => String(cell.textContent).includes('Тбилиси')))
  assert.ok(requests.some(url => url.includes('/api/discover/likes')))
  assert.equal(getElement('discover-global-panel').hidden, true)
})

test('город из ссылки виден в кнопке выбора города', async () => {
  const { getElement, requests } = loadApp('?view=discover&city=1&cityName=' + encodeURIComponent('Самара'))
  await settle()
  const citySelect = getElement('discover-city')
  assert.equal(citySelect.children[0].textContent, 'Самара')
  assert.equal(citySelect.value, 'Самара')
  assert.ok(requests.some(url => url.includes('city=1')))
})

test('общий рейтинг по лайкам показывает список', async () => {
  const { getElement, requests } = loadApp()
  await settle()
  const rank = getElement('discover-rank')
  rank.value = 'global'
  await rank.onchange()
  const panel = getElement('discover-global-panel')
  assert.notEqual(panel.textContent, 'Не удалось загрузить подборку. Попробуй еще раз.')
  const row = panel.children[0].children[0]
  assert.equal(row.children[0].textContent, 'Глобальный')
  assert.equal(row.children[1].children[1].textContent, '5')
  assert.equal(row.children[2].children[1].textContent, '1')
  assert.ok(!row.children.some(cell => String(cell.textContent).includes('Тбилиси')))
  assert.ok(requests.some(url => url.includes('/api/discover/likes/top')))
  assert.equal(getElement('discover-personal-panel').hidden, true)
})

test('автор редактирует и удаляет заведение из отдельной кнопки', async () => {
  const place = { id: 1, name: 'Шаурма', city_name: 'Тбилиси' }
  const detail = { place, can_edit: true, can_delete: true, reviews: [], dishes: [] }
  const { getElement, calls } = loadApp('?place=1', { placeDetail: detail })
  await settle()
  await settle()
  const manage = getElement('place-manage-actions')
  assert.equal(manage.hidden, false)
  assert.equal(manage.children[0].textContent, 'Редактировать')
  assert.equal(getElement('place-edit-actions').hidden, true)

  manage.children[0].click()
  const editActions = getElement('place-edit-actions')
  const editForm = editActions.children[0]
  assert.equal(editActions.hidden, false)
  assert.equal(editForm.hidden, false)

  const delBtn = editForm.children[4].children[2]
  assert.equal(delBtn.title, 'Удалить место')
  delBtn.click()
  await settle()
  await settle()
  assert.ok(calls.some(call => call.method === 'DELETE' && call.url.includes('/api/place?place_id=1')))
  assert.equal(editActions.hidden, true)
})

test('кнопка редактирования заведения скрыта без права правки', async () => {
  const place = { id: 2, name: 'Шаурма', city_name: 'Тбилиси' }
  const detail = { place, can_edit: false, can_delete: false, reviews: [], dishes: [] }
  const { getElement } = loadApp('?place=2', { placeDetail: detail })
  await settle()
  await settle()
  const actions = getElement('place-manage-actions')
  assert.equal(actions.hidden, true)
  assert.equal(actions.children.length, 0)
})

test('в форме заведения без права удаления нет корзины', async () => {
  const place = { id: 3, name: 'Шаурма', city_name: 'Тбилиси' }
  const detail = { place, can_edit: true, can_delete: false, reviews: [], dishes: [] }
  const { getElement } = loadApp('?place=3', { placeDetail: detail })
  await settle()
  await settle()
  getElement('place-manage-actions').children[0].click()
  const form = getElement('place-edit-actions').children[0]
  assert.equal(form.children[4].children.length, 2)
})

test('обводка бегунка и отметки меняются при движении по шкале и обратно', async () => {
  const place = { id: 1, name: 'Шаурма', city_name: 'Тбилиси' }
  const { getElement } = loadApp('?place=1&t=fixture', { placeDetail: { place, reviews: [], dishes: [] } })
  await settle()
  const rater = getElement('place-rate-slot').children.find(node => node.className === 'rater')
  const slider = rater.children.find(node => node.className === 'arc-gauge').children[0]
  const svgClass = name => slider.children.filter(node => node.getAttribute('class')?.split(' ').includes(name))
  const [thumb, star] = svgClass('arc-thumb-group')[0].children
  const majorTicks = svgClass('arc-tick-major')
  const dots = svgClass('arc-pulse-dot')
  const gradient = svgClass('arc-fill')[0].style.stroke

  assert.equal(thumb.style.stroke, `var(--arc-thumb-idle-stroke, ${star.style.fill})`)
  assert.ok([...majorTicks.slice(1), ...dots.slice(1)].every(node => node.style.stroke === ''))

  slider.getBoundingClientRect = () => ({ left: 0, top: 0, width: 260, height: 158 })
  slider.listeners.pointerdown({ clientX: 123, clientY: 40, pointerId: 1, preventDefault() {} })
  assert.equal(slider.getAttribute('aria-valuenow'), '2.9')
  assert.equal(thumb.style.stroke, star.style.fill)
  assert.equal(majorTicks[1].style.stroke, gradient)
  assert.equal(dots[1].style.stroke, gradient)
  assert.equal(majorTicks[2].style.stroke, '')
  assert.equal(dots[2].style.stroke, '')

  slider.listeners.pointermove({ clientX: 38, clientY: 132 })
  slider.listeners.pointerup({ pointerId: 1 })
  assert.equal(slider.getAttribute('aria-valuenow'), '1.0')
  assert.equal(thumb.style.stroke, star.style.fill)
  assert.ok([...majorTicks.slice(1), ...dots.slice(1)].every(node => node.style.stroke === ''))
})

test('форма использует город на карте и геолокацию только по кнопке', () => {
  const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8')
  const add = html.match(/<section id="add-view"[\s\S]*?<\/section>/)[0]
  assert.match(add, /workspace-add-name[\s\S]+workspace-point-map[\s\S]+workspace-point-city[\s\S]+workspace-publish/)
  assert.match(html, /<section id="profile-view"[\s\S]+<details id="workspace-language-menu"/)
  assert.ok(html.indexOf('id="workspace-language-menu"') > html.indexOf('id="profile-view"'))
  assert.doesNotMatch(add, /workspace-add-(?:lat|lon|address|cities)|workspace-(?:open|confirm|remove)-point|type="number"/)
  const workspace = fs.readFileSync(path.join(__dirname, 'workspace.js'), 'utf8')
  assert.doesNotMatch(workspace, /input\.type = 'search'|geo(?:location|position)|(?:local|session)Storage/i)
  assert.match(workspace, /createLocateControl\(async button => \{[\s\S]+await requestUserLocation\(\)/)
  assert.match(workspace, /keep_city: true/)
  assert.match(workspace, /selectedPoint = null\n            map\.jumpTo/)
  assert.match(workspace, /if \(selectedPoint\) Object\.assign\(body, selectedPoint, \{ confirmed_point: true \}\)/)
})
