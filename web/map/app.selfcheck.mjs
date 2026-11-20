import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(join(dir, 'app.js'), 'utf8')
const body = name => {
  const match = source.match(new RegExp(`^  (?:async )?function ${name}\\([^)]*\\) \\{\\n([\\s\\S]*?)\\n  \\}\\n`, 'm'))
  assert.ok(match, `function ${name} not found`)
  return match[1]
}

const expression = source.match(/const canInteract = (Boolean\(getInitData\(\) \|\| panelToken\))/)?.[1]
assert.ok(expression, 'canInteract must accept the panel token')
const canInteract = (initData, panelToken) =>
  new Function('getInitData', 'panelToken', `return ${expression}`)(() => initData, panelToken)
assert.equal(canInteract('', 'signed'), true)
assert.equal(canInteract('init', ''), true)
assert.equal(canInteract('', ''), false)

assert.doesNotMatch(source, /Boolean\(getInitData\(\)\)/)
assert.doesNotMatch(source, /if \(!getInitData\(\)\)/)
assert.match(body('updateBookmarkButton'), /const canSave = canInteract/)
assert.match(body('renderDishes'), /const canRate = canInteract/)
assert.match(body('renderSelectedCard'), /const canRate = canInteract/)
assert.match(source, /if \(!chosen \|\| !canInteract\) return/)
assert.match(body('reportClientVersion'), /if \(!canInteract\) return/)

const listBody = body('appendListItem')
assert.match(listBody, /select\(place, true\)/)
assert.match(listBody, /map\.jumpTo/)
assert.doesNotMatch(listBody, /openFullPlace|location\.assign/)
assert.match(body('syncTelegramBackButton'), /isSavedView \|\| Boolean\(singlePlaceID\)/)
const backBody = body('handleTelegramBack')
assert.match(backBody, /discover-global-panel'\)\.hidden = true\n\s+backFromDiscover\(\)/)
assert.match(backBody, /isSavedView \|\| singlePlaceID/)
assert.match(backBody, /url\.searchParams\.set\('city', String\(singlePlaceCityID\)\)/)
assert.match(body('bootSinglePlace'), /singlePlaceCityID = data\.city_id/)
assert.match(source, /showRank\('personal'\)/)
assert.match(source, /const cityName = query\.get\('cityName'\) \|\| ''/)
assert.match(source, /let discoverCity = cityName \|\| catalogCity \|\| ''/)
assert.match(body('loadDiscover'), /rankSelect\.onchange = \(\) => showRank\(rankSelect\.value\)/)
assert.match(body('renderDiscoverCard'), /stats\.textContent = rating\(place\) \|\| text\.unrated/)
assert.doesNotMatch(source, /\$\('discover-personal'\)|\$\('discover-global'\)/)
const markup = readFileSync(join(dir, 'index.html'), 'utf8')
const rankRow = markup.match(/<div class="discover-rank-actions">([\s\S]*?)<\/div>/)?.[1]
assert.ok(rankRow, 'rank filters row not found')
assert.match(rankRow, /id="discover-rank"[^>]*class="chip-action is-active"/)
assert.match(rankRow, /id="discover-city" class="chip-action"/)
const topActions = markup.match(/<div id="top-actions" class="top-actions" hidden>([\s\S]*?)<\/div>/)?.[1]
assert.ok(topActions, 'top actions row not found')
assert.match(topActions, /id="discover-entry" class="chip-action discover-entry"/)
assert.doesNotMatch(markup, /id="controls-row"[\s\S]*?id="discover-entry"/)
const css = readFileSync(join(dir, 'style.css'), 'utf8')
assert.match(css, /\.discover-rank-actions \.chip-action \{ flex: 0 0 8rem; min-width: 0; text-align: center; \}/)
assert.match(css, /\.discover-rank-actions \.chip-action\.is-active \{ background: var\(--accent\)/)
assert.match(css, /\.filter-chip-btn, \.sort-btn, \.discover-entry, #filter,[\s\S]*?\{\s+width: 7\.25rem;/)
assert.doesNotMatch(css, /\.sort-btn \{[^}]*width:/)
assert.match(css, /#filter\[hidden\] \{ display: inline-flex; visibility: hidden; \}/)
assert.match(css, /\.list-head \{[^}]*flex-wrap: nowrap;/)
assert.match(css, /\.sort-icon \{ width: 1\.15rem; height: 1\.15rem; \}/)
assert.match(css, /\.top-actions \{ display: flex; justify-content: flex-end; margin-bottom: 0\.6rem; \}/)
assert.match(body('renderFilterChips'), /\['all', text\.filterAll\],\s+\['rated', text\.filterRated\]/)
assert.doesNotMatch(source, /filterSaved/)
assert.match(body('renderPlacesData'), /topActions\.hidden = Boolean\(singlePlaceID\)/)
