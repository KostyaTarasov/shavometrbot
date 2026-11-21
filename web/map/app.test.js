const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const appPath = path.join(__dirname, 'app.js')

function element(id = '') {
  return {
    id,
    textContent: '',
    hidden: false,
    value: '',
    options: [],
    children: [],
    style: {},
    dataset: {},
    classList: { add() {}, remove() {}, contains() { return false } },
    setAttribute() {},
    getAttribute() { return null },
    append(...nodes) { this.children.push(...nodes) },
    appendChild(node) { this.children.push(node); return node },
    remove() {},
    addEventListener() {},
    removeEventListener() {},
    click() { if (typeof this.onclick === 'function') this.onclick() },
    closest() { return null },
    querySelector() { return null },
    querySelectorAll() { return [] },
    focus() {},
    getBoundingClientRect() { return { top: 0, left: 0, width: 0, height: 0 } },
  }
}

function loadApp(search = '?view=discover') {
  const elements = new Map()
  const requests = []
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
    createElement: () => element(),
    createElementNS: () => element(),
    querySelector: () => element(),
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
    BackButton: { show() {}, hide() {}, onClick() {}, offClick() {} },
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
    history: { replaceState() {}, pushState() {} },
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
      } else {
        payload = { ok: true }
      }
      return { ok: true, status: 200, json: async () => payload }
    },
  }
  context.window.window = context.window
  context.globalThis = context
  vm.runInNewContext(fs.readFileSync(appPath, 'utf8'), context, { filename: appPath })
  return { elements, getElement, requests }
}

const settle = () => new Promise(resolve => setTimeout(resolve, 0))

test('личный рейтинг по лайкам открывается сразу', async () => {
  const { getElement, requests } = loadApp()
  await settle()
  assert.equal(getElement('discover-rank-title').textContent, 'Сердца и приговоры:')
  const rank = getElement('discover-rank')
  assert.equal(rank.value, 'personal')
  assert.equal(rank.children.length, 2)
  assert.deepEqual(rank.children.map(o => o.textContent), ['Мои', 'Всех'])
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
