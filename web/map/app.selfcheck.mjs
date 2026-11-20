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
assert.match(body('syncTelegramBackButton'), /\|\| Boolean\(singlePlaceID\)/)
assert.match(source, /const nearbyZoom = 12/)
assert.match(source, /maxZoom: 13/)
assert.match(body('fitNearbyBounds'), /zoom: nearbyZoom/)
assert.doesNotMatch(source, /zoom: 14/)
const backBody = body('handleTelegramBack')
assert.match(backBody, /discover-global-panel'\)\.hidden = true\n\s+backFromDiscover\(\)/)
assert.match(backBody, /\} else if \(singlePlaceID\) \{/)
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
const filterRow = markup.match(/<div id="filter-chips" class="filter-chips" hidden>([\s\S]*?)\n        <\/div>/)?.[1]
assert.ok(filterRow, 'filter row not found')
assert.match(filterRow, /id="filter-menu-trigger" class="filter-chip-btn"/)
assert.match(filterRow, /id="filter-menu-options" class="filter-menu-options"/)
assert.match(filterRow, /id="sort" class="sort-btn"/)
assert.match(filterRow, /id="discover-entry" class="chip-action discover-entry"/)
const controlsRow = markup.match(/<div id="controls-row" class="controls-row" hidden>([\s\S]*?)\n        <\/div>/)?.[1]
assert.ok(controlsRow, 'controls row not found')
assert.match(controlsRow, /id="filter" class="chip filter-chip"/)
assert.doesNotMatch(controlsRow, /discover-entry/)
assert.doesNotMatch(markup, /discover-restart|top-actions/)
const css = readFileSync(join(dir, 'style.css'), 'utf8')
assert.match(css, /\.discover-rank-actions \.chip-action \{ flex: 0 0 8rem; min-width: 0; text-align: center; \}/)
assert.match(css, /\.discover-rank-actions \.chip-action\.is-active \{ background: var\(--accent\)/)
assert.match(css, /\.filter-chip-btn, \.sort-btn, \.discover-entry, #filter,[\s\S]*?\{\s+width: 8rem;/)
assert.doesNotMatch(css, /\.sort-btn \{[^}]*width:/)
assert.match(css, /#filter\[hidden\] \{ display: inline-flex; visibility: hidden; \}/)
assert.match(css, /\.filter-chip-btn\.is-active, #filter\[aria-pressed="true"\] \{ background: var\(--accent\)/)
assert.match(css, /\.filter-chips \{[^}]*justify-content: center;/)
assert.doesNotMatch(markup, /id="list-title"|aria-labelledby="list-title"/)
assert.match(source, /\$\('list'\)\.setAttribute\('aria-label', text\.list\)/)
assert.match(body('applyFilter'), /filter\.setAttribute\('aria-pressed', String\(hideUncertain\)\)/)
assert.match(css, /\.filter-chips \{[^}]*flex-wrap: wrap;/)
assert.match(css, /\.sort-icon \{ width: 1\.15rem; height: 1\.15rem; \}/)
assert.match(css, /\.filter-menu-options \.filter-chip-btn \{ width: 100%; \}/)
assert.doesNotMatch(css, /\.stage \{[^}]*margin-top:/)
assert.match(body('renderFilterChips'), /\['all', text\.filterAll\],\s+\['rated', text\.filterRated\],\s+\['saved', text\.filterSaved\]/)
assert.match(source, /let filterMode = \(query\.get\('filter'\) === 'rated' \|\| viewParam === 'saved'\) \? 'rated' : 'all'/)
assert.doesNotMatch(source, /isSavedView|discover-restart|limit: '50'/)
