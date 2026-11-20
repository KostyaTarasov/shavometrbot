const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const appPath = path.join(__dirname, 'app.js')

function element(id = '') {
  const classes = new Set()
  return {
    id,
    textContent: '',
    hidden: false,
    value: '',
    options: [],
    children: [],
    style: {},
    dataset: {},
    classList: {
      add: name => classes.add(name),
      remove: name => classes.delete(name),
      contains: name => classes.has(name),
      toggle: (name, on) => { if (on) classes.add(name); else classes.delete(name); },
    },
    setAttribute() {},
    getAttribute() { return null },
    append(...nodes) { this.children.push(...nodes) },
    appendChild(node) { this.children.push(node); return node },
    remove() {},
    addEventListener() {},
    removeEventListener() {},
    click() { if (typeof this.onclick === 'function') this.onclick() },
    closest() { return this },
    querySelector() { return null },
    querySelectorAll() { return [] },
    focus() {},
    getBoundingClientRect() { return { top: 0, left: 0, width: 0, height: 0 } },
  }
}

function loadApp(search = '?view=discover') {
  const elements = new Map()
  const requests = []
  let backHandler
  const getElement = id => {
    if (!elements.has(id)) elements.set(id, element(id))
    return elements.get(id)
  }
  for (const id of ['discover-view', 'places', 'selected', 'dish-subview', 'bottom-nav', 'filter-chips', 'controls-row', 'status']) {
    getElement(id).hidden = true
  }
  const document = {
    title: '',
    activeElement: element(),
    documentElement: element('html'),
    body: element('body'),
    getElementById: getElement,
    createElement: () => element(),
    createElementNS: () => element(),
    querySelector: () => null,
    querySelectorAll: () => [],
    addEventListener() {},
    removeEventListener() {},
  }
  const app = {
    initData: '',
    initDataUnsafe: { user: { language_code: 'ru' } },
    version: '7.0',
    platform: 'android',
    ready() {},
    expand() {},
    onEvent() {},
    offEvent() {},
    sendData() {},
    close() {},
    BackButton: { show() {}, hide() {}, onClick(handler) { backHandler = handler }, offClick() {} },
    HapticFeedback: { impactOccurred() {}, selectionChanged() {} },
  }
  const context = {
    console,
    setTimeout,
    clearTimeout,
    URL,
    URLSearchParams,
    AbortController,
    MutationObserver: class { observe() {} disconnect() {} },
    document,
    location: {
      href: 'https://example.test/shavometr/map/' + search,
      search,
      hash: '',
    },
    history: {
      replaceState(_state, _title, url) {
        context.location.href = String(url)
        context.location.search = new URL(String(url)).search
      },
      pushState() {},
    },
    navigator: { language: 'ru' },
    window: {
      Telegram: { WebApp: app },
      addEventListener() {},
      removeEventListener() {},
      scrollTo() {},
      scrollY: 0,
      matchMedia: () => ({ matches: false }),
      visualViewport: null,
    },
    matchMedia: () => ({ matches: false }),
    requestAnimationFrame: fn => setTimeout(fn, 0),
    fetch: async endpoint => {
      const url = String(endpoint)
      requests.push(url)
      let payload
      if (url.includes('/api/discover/likes/top')) {
        payload = [{ id: 2, name: 'Глобальный', city_name: 'Тбилиси', likes: 5, dislikes: 1 }]
      } else if (url.includes('/api/discover/likes')) {
        payload = [{ id: 1, name: 'Личный', city_name: 'Тбилиси', likes: 3, dislikes: 0 }]
      } else if (url.includes('/api/discover')) {
        payload = { places: [] }
      } else if (url.includes('/api/places')) {
        payload = { city: 'Тбилиси', places: [{ id: 7, name: 'Шаурма', lat: 41.7, lon: 44.8, saved: true }] }
      } else {
        payload = { ok: true }
      }
      return { ok: true, status: 200, json: async () => payload }
    },
  }
  context.window.window = context.window
  context.globalThis = context
  vm.runInNewContext(fs.readFileSync(appPath, 'utf8'), context, { filename: appPath })
  return { elements, getElement, requests, location: context.location, back: () => backHandler?.() }
}

const settle = () => new Promise(resolve => setTimeout(resolve, 0))

test('личный рейтинг по лайкам открывается сразу', async () => {
  const { getElement, requests } = loadApp()
  await settle()
  const rank = getElement('discover-rank')
  assert.equal(rank.value, 'personal')
  assert.equal(rank.children.length, 2)
  assert.deepEqual(rank.children.map(o => o.textContent), ['Мои лайки', 'Все'])
  const panel = getElement('discover-personal-panel')
  assert.notEqual(panel.textContent, 'Не удалось загрузить подборку. Попробуй еще раз.')
  assert.match(panel.children[0].children[0].textContent, /❤️ 3/)
  assert.ok(requests.some(url => url.includes('/api/discover/likes?')))
  assert.equal(getElement('discover-global-panel').hidden, true)
})

test('общий рейтинг по лайкам показывает список', async () => {
  const { getElement, requests } = loadApp()
  await settle()
  const rank = getElement('discover-rank')
  rank.value = 'global'
  await rank.onchange()
  const panel = getElement('discover-global-panel')
  assert.notEqual(panel.textContent, 'Не удалось загрузить подборку. Попробуй еще раз.')
  assert.match(panel.children[0].children[0].textContent, /❤️ 5/)
  assert.ok(requests.some(url => url.includes('/api/discover/likes/top?')))
  assert.equal(getElement('discover-personal-panel').hidden, true)
})

test('нижние кнопки панели переключают «Сохранённые» и возвращаются назад', async () => {
  const { getElement, requests, location, back } = loadApp('?city=2&lang=ru')
  await settle()
  await settle()
  await settle()
  assert.ok(requests.some(url => url.includes('/api/places')), requests.join(', '))
  assert.equal(getElement('bottom-nav').hidden, false)
  assert.equal(getElement('nearby-entry').textContent, '📍 Рядом')
  assert.equal(getElement('discover-entry').textContent, '💌 Мэтч')
  assert.equal(getElement('saved-entry').textContent, 'Сохраненные')

  getElement('saved-entry').click()
  assert.equal(getElement('saved-entry').classList.contains('is-active'), true)
  assert.equal(new URL(location.href).searchParams.get('view'), 'saved')

  back()
  assert.equal(getElement('saved-entry').classList.contains('is-active'), false)
  assert.equal(new URL(location.href).searchParams.has('view'), false)
})
