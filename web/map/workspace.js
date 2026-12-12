(() => {
  'use strict'

  const labels = {
    ru: {
      nav: 'Основные разделы', nearby: 'Рядом', discover: 'Мэтч', add: 'Добавить', profile: 'Профиль',
      addTitle: 'Добавить заведение', name: 'Название', address: 'Публичный адрес', point: 'Точка на карте (необязательно)',
      pointSet: 'Точка выбрана · изменить', removePoint: 'Убрать', closePoint: 'Закрыть карту',
      moveMap: 'Передвинь карту, чтобы метка оказалась над входом', confirmPoint: 'Подтвердить точку', zoomIn: 'Приблизь карту, чтобы точнее поставить метку',
      pointPublic: 'Точка заведения станет видна на карте после публикации', pointError: 'Карта не загрузилась. Можно добавить место без точки.', publish: 'Опубликовать',
      addedPlace: 'Заведение добавлено', openPlace: 'Открыть заведение',
      retry: 'Повторить', settings: 'Настройки', publicName: 'Показывать моё имя в отзывах', language: 'Язык интерфейса',
      achievements: 'Достижения', noBadges: 'Первая отметка появится, когда первым оценишь заведение или добавишь фото к отзыву', level: 'Уровень', ratings: 'Оценок', added: 'Мест добавлено',
      pioneer: 'Первым оценено', city: 'Город', chooseCity: 'Выбери город',
      previous: 'Предыдущая страница', next: 'Следующая страница', noCities: 'Города не найдены',
      savedSettings: 'Сохранено', nextRank: 'Следующий уровень с {n} оценок',
      ranks: ['Новичок', 'Дегустатор', 'Знаток', 'Гуру шаурмы'],
      badges: ['Первооткрыватель', 'Фотоохотник', 'Автор отзывов', 'Знаток меню', 'Путешественник', 'Картограф'],
    },
    en: {
      nav: 'Main sections', nearby: 'Nearby', discover: 'Match', add: 'Add', profile: 'Profile',
      addTitle: 'Add a place', name: 'Name', address: 'Public address', point: 'Map point (optional)',
      pointSet: 'Pin selected · edit', removePoint: 'Remove', closePoint: 'Close map',
      moveMap: 'Move the map to place the pin over the entrance', confirmPoint: 'Confirm pin', zoomIn: 'Zoom in to place the pin more precisely',
      pointPublic: 'The venue pin will be public after publishing', pointError: 'The map didn’t load. You can add the place without a pin.', publish: 'Publish',
      addedPlace: 'Place added', openPlace: 'Open place',
      retry: 'Try again', settings: 'Settings', publicName: 'Show my name in reviews', language: 'Interface language',
      achievements: 'Achievements', noBadges: 'Earn your first badge by rating a place first or adding a photo to a review', level: 'Level', ratings: 'Ratings', added: 'Places added',
      pioneer: 'First ratings', city: 'City', chooseCity: 'Choose a city',
      previous: 'Previous page', next: 'Next page', noCities: 'No cities found',
      savedSettings: 'Saved', nextRank: 'Next rank at {n} ratings',
      ranks: ['Newcomer', 'Taster', 'Connoisseur', 'Shawarma guru'],
      badges: ['Pioneer', 'Photo hunter', 'Reviewer', 'Menu critic', 'Traveler', 'Mapper'],
    },
    ka: {
      nav: 'მთავარი სექციები', nearby: 'ახლოს', discover: 'სვაიპი', add: 'დამატება', profile: 'პროფილი',
      addTitle: 'ადგილის დამატება', name: 'სახელი', address: 'საჯარო მისამართი', point: 'წერტილი რუკაზე (არასავალდებულო)',
      pointSet: 'წერტილი არჩეულია · შეცვლა', removePoint: 'წაშლა', closePoint: 'რუკის დახურვა',
      moveMap: 'გადაადგილე რუკა და ნიშნული შესასვლელთან მიიტანე', confirmPoint: 'წერტილის დადასტურება', zoomIn: 'გაადიდე რუკა, რომ ნიშნული ზუსტად დასვა',
      pointPublic: 'გამოქვეყნების შემდეგ ადგილის წერტილი საჯარო იქნება', pointError: 'რუკა ვერ ჩაიტვირთა. შეგიძლია ადგილი წერტილის გარეშეც დაამატო.', publish: 'გამოქვეყნება',
      addedPlace: 'ადგილი დაემატა', openPlace: 'ადგილის გახსნა',
      retry: 'სცადე ხელახლა', settings: 'პარამეტრები', publicName: 'აჩვენე ჩემი სახელი მიმოხილვებში', language: 'ინტერფეისის ენა',
      achievements: 'მიღწევები', noBadges: 'პირველი სამკერდე ნიშნისთვის პირველმა შეაფასე ადგილი ან მიმოხილვას ფოტო დაურთე', level: 'დონე', ratings: 'შეფასებები', added: 'დამატებული ადგილები',
      pioneer: 'პირველი შეფასება', city: 'ქალაქი', chooseCity: 'აირჩიე ქალაქი',
      previous: 'წინა გვერდი', next: 'შემდეგი გვერდი', noCities: 'ქალაქები არ მოიძებნა',
      savedSettings: 'შენახულია', nextRank: 'შემდეგი დონე: {n} შეფასება',
      ranks: ['დამწყები', 'დეგუსტატორი', 'მცოდნე', 'შაურმის გურუ'],
      badges: ['პირველაღმომჩენი', 'ფოტომონადირე', 'მიმომხილველი', 'მენიუს მცოდნე', 'მოგზაური', 'კარტოგრაფი'],
    },
  }

  window.createShavWorkspace = ({ $, lang, text, api, haptic, feedback, error, openPlace, reloadLanguage, selectView, loadMapLibrary, mapStyle }) => {
    const copy = labels[lang]
    const nav = $('workspace-dock')
    const buttons = [...nav.querySelectorAll('button[data-view]')]
    document.querySelectorAll('[data-copy]').forEach(node => { node.textContent = copy[node.dataset.copy] })
    nav.setAttribute('aria-label', copy.nav)
    const element = (tag, value, className) => {
      const node = document.createElement(tag)
      if (value !== undefined) node.textContent = value
      if (className) node.className = className
      return node
    }
    const button = (name, action) => {
      const node = element('button', name, 'chip-action')
      node.type = 'button'
      node.addEventListener('click', action)
      return node
    }
    const subscribers = new Set()
    let preferred = null
    const setPreferred = value => {
      preferred = value
      for (const refresh of subscribers) refresh()
    }

    function cityPicker(root, { saveOnChange = false, onChange = () => {} } = {}) {
      let selected = null
      let firstLoad = true
      let requestID = 0
      let data = { cities: [], page: 1, pages: 1 }
      const title = element('label', copy.city)
      const select = element('select')
      select.required = !saveOnChange
      title.append(select)
      const pages = element('div', undefined, 'workspace-city-pages')
      const previous = button('‹', () => load(data.page - 1))
      previous.setAttribute('aria-label', copy.previous)
      const next = button('›', () => load(data.page + 1))
      next.setAttribute('aria-label', copy.next)
      const page = element('span', '', 'muted-note')
      pages.append(previous, page, next)
      const status = element('p', '', 'form-feedback')
      status.setAttribute('role', 'status')
      root.append(title, pages, status)
      const draw = () => {
        const available = new Map()
        if (preferred?.id && preferred.name) available.set(preferred.id, preferred)
        if (selected?.id) available.set(selected.id, selected)
        for (const entry of data.cities) available.set(entry.id, entry)
        const placeholder = element('option', copy.chooseCity)
        placeholder.value = ''
        select.replaceChildren(placeholder)
        for (const city of available.values()) {
          const option = element('option', city.name)
          option.value = String(city.id)
          select.append(option)
        }
        select.value = selected?.id ? String(selected.id) : ''
        onChange(selected?.id || 0)
        pages.hidden = data.pages < 2
        page.textContent = data.page + ' / ' + data.pages
        previous.disabled = data.page <= 1
        next.disabled = data.page >= data.pages
      }
      draw()
      subscribers.add(draw)
      async function load(pageNumber = 1) {
        const id = ++requestID
        try {
          feedback(status, text.loading)
          data = await api('./api/cities', { search: { page: String(pageNumber) } }).then(result => id === requestID ? result : data)
          if (id !== requestID) return
          if (firstLoad) {
            firstLoad = false
            if (!preferred && data.preferred) setPreferred(data.preferred)
            if (!selected) selected = preferred
          }
          draw()
          feedback(status, data.cities.length ? '' : copy.noCities)
        } catch (cause) {
          if (id === requestID) feedback(status, error(cause, text.unavailable), 'error')
        }
      }
      select.addEventListener('change', async () => {
        const option = select.selectedOptions[0]
        const city = option?.value ? { id: Number(option.value), name: option.textContent } : null
        if (!saveOnChange) {
          selected = city
          onChange(selected?.id || 0)
          return
        }
        if (!city) { draw(); return }
        const old = selected
        selected = city
        select.disabled = true
        try {
          await api('./api/city', { method: 'POST', body: { city_id: city.id } })
          setPreferred(city)
          feedback(status, copy.savedSettings, 'ok')
        } catch (cause) {
          selected = old
          draw()
          feedback(status, error(cause, text.unavailable), 'error')
        } finally { select.disabled = false }
      })
      return {
        load,
        value: () => Number(select.value),
        sync: city => { selected = city || null; draw() },
      }
    }

    const profileCity = cityPicker($('workspace-profile-cities'), { saveOnChange: true })
    let addOpened = false
    let profileLoaded = false
    let profileRequest
    let addedID = 0
    const addForm = $('workspace-add-form')
    const addStatus = $('workspace-add-status')
    const publish = addForm.querySelector('[type="submit"]')
    const pointPanel = $('workspace-point-panel')
    const pointMapNode = $('workspace-point-map')
    const pointStatus = $('workspace-point-status')
    const openPoint = $('workspace-open-point')
    const removePoint = $('workspace-remove-point')
    const confirmPoint = $('workspace-confirm-point')
    const retryPoint = $('workspace-retry-point')
    pointMapNode.setAttribute('aria-label', copy.point)
    let pointCity = 0
    let selectedPoint = null
    let pointMap = null
    let mapAttempt = 0
    let mapTimer
    let publishing = false

    const addCity = cityPicker($('workspace-add-cities'), { onChange(id) {
      if (pointCity === id) return
      pointCity = id
      selectedPoint = null
      closePoint()
    } })

    function updatePoint() {
      openPoint.disabled = publishing || !pointCity
      removePoint.disabled = publishing
      openPoint.setAttribute('aria-expanded', String(!pointPanel.hidden))
      openPoint.textContent = !pointPanel.hidden ? copy.closePoint : selectedPoint ? copy.pointSet : copy.point
      removePoint.hidden = !selectedPoint || !pointPanel.hidden
      $('workspace-point-hint').hidden = !selectedPoint
      publish.disabled = publishing || !pointPanel.hidden
    }

    function closePoint() {
      mapAttempt++
      clearTimeout(mapTimer)
      pointMap?.remove()
      pointMap = null
      pointPanel.hidden = true
      updatePoint()
    }

    async function showPoint() {
      if (!pointCity || !loadMapLibrary) return
      const attempt = ++mapAttempt
      const cityID = pointCity
      pointPanel.hidden = false
      retryPoint.hidden = true
      confirmPoint.disabled = true
      updatePoint()
      const fail = () => {
        if (attempt !== mapAttempt) return
        mapAttempt++
        clearTimeout(mapTimer)
        pointMap?.remove()
        pointMap = null
        confirmPoint.disabled = true
        retryPoint.hidden = false
        feedback(pointStatus, copy.pointError, 'error')
      }
      feedback(pointStatus, text.loading)
      mapTimer = setTimeout(fail, 12000)
      try {
        const [gl, { places }] = await Promise.all([
          loadMapLibrary(),
          selectedPoint ? { places: [] } : api('./api/places', { search: { city: String(cityID) } }).catch(() => ({ places: [] })),
        ])
        if (attempt !== mapAttempt) return
        const bounds = new gl.LngLatBounds()
        for (const p of places || []) {
          if (Number.isFinite(p.lat) && Number.isFinite(p.lon)) bounds.extend([p.lon, p.lat])
        }
        pointMap = new gl.Map({
          container: pointMapNode,
          style: mapStyle(),
          ...(selectedPoint ? { center: [selectedPoint.lon, selectedPoint.lat], zoom: 16 }
            : !bounds.isEmpty() ? { bounds, fitBoundsOptions: { padding: 44, maxZoom: 13 } }
              : { center: [10, 40], zoom: 2 }),
          dragRotate: false,
          pitchWithRotate: false,
          touchPitch: false,
          scrollZoom: false,
          attributionControl: false,
        })
        pointMap.touchZoomRotate.disableRotation()
        pointMap.addControl(new gl.NavigationControl({ showCompass: false }), 'top-right')
        pointMap.addControl(new gl.AttributionControl({ compact: true }), 'bottom-left')
        let ready = false
        const syncZoom = () => {
          if (attempt !== mapAttempt || !ready) return
          const zoomIn = pointMap.getZoom() < 13
          confirmPoint.disabled = zoomIn
          feedback(pointStatus, zoomIn ? copy.zoomIn : '')
        }
        pointMap.on('webglcontextlost', fail)
        pointMap.once('load', () => {
          if (attempt !== mapAttempt) return
          ready = true
          clearTimeout(mapTimer)
          syncZoom()
        })
        pointMap.on('zoomend', syncZoom)
      } catch {
        fail()
      }
    }

    openPoint.addEventListener('click', () => { if (pointPanel.hidden) showPoint(); else closePoint() })
    retryPoint.addEventListener('click', showPoint)
    pointPanel.addEventListener('keydown', event => {
      if (event.key !== 'Escape') return
      event.preventDefault()
      event.stopPropagation()
      closePoint()
      openPoint.focus()
    })
    removePoint.addEventListener('click', () => {
      selectedPoint = null
      updatePoint()
      openPoint.focus()
    })
    confirmPoint.addEventListener('click', () => {
      if (!pointMap || confirmPoint.disabled) return
      const { lat, lng } = pointMap.getCenter().wrap()
      selectedPoint = { lat, lon: lng }
      closePoint()
      openPoint.focus()
      haptic('selection')
    })

    addForm.addEventListener('submit', async event => {
      event.preventDefault()
      if (publish.disabled) return
      const cityID = addCity.value()
      const name = $('workspace-add-name').value.trim()
      if (!cityID || !name) return
      const body = { city_id: cityID, name, address: $('workspace-add-address').value.trim() }
      if (selectedPoint) Object.assign(body, selectedPoint, { confirmed_point: true })
      publishing = true
      updatePoint()
      feedback(addStatus, text.loading)
      $('workspace-open-added').hidden = true
      try {
        const result = await api('./api/places', { method: 'POST', body })
        addedID = Number(result.id)
        for (const id of ['workspace-add-name', 'workspace-add-address']) $(id).value = ''
        selectedPoint = null
        closePoint()
        $('workspace-open-added').hidden = !addedID
        profileLoaded = false
        haptic('notification', 'success')
        feedback(addStatus, copy.addedPlace, 'ok')
      } catch (cause) { feedback(addStatus, error(cause, text.unavailable), 'error') }
      finally { publishing = false; updatePoint() }
    })
    $('workspace-open-added').addEventListener('click', () => openPlace(addedID))

    const profileStatus = $('workspace-profile-status')
    const profileRetry = $('workspace-profile-retry')
    const publicName = $('workspace-public-name')
    const language = $('workspace-language')
    let oldLanguage = lang
    function loadProfile() {
      if (profileRequest) return profileRequest
      profileRetry.hidden = true
      feedback(profileStatus, text.loading)
      profileRequest = api('./api/profile').then(p => {
        const rank = copy.ranks[p.rank] ? p.rank : 0
        const count = p.ratings_count ?? 0
        $('workspace-profile-level').textContent = copy.level + ' ' + (rank + 1)
        $('workspace-profile-rank').textContent = copy.ranks[rank]
        const next = $('workspace-profile-next')
        const progress = $('workspace-profile-progress')
        next.textContent = p.next_rank ? copy.nextRank.replace('{n}', p.next_rank) : ''
        next.hidden = progress.hidden = !p.next_rank
        if (p.next_rank) {
          progress.max = p.next_rank
          progress.value = count
        }
        $('workspace-rating-count').textContent = count
        $('workspace-added-count').textContent = p.places_added ?? 0
        $('workspace-pioneer-count').textContent = p.pioneered_count ?? 0
        const badges = $('workspace-profile-badges')
        const icons = ['🧭', '📷', '✍️', '🍴', '🌍', '📍']
        badges.replaceChildren()
        for (const id of new Set(Array.isArray(p.badges) ? p.badges : [])) {
          if (!copy.badges[id]) continue
          const item = element('li', undefined, 'workspace-badge')
          const icon = element('span', icons[id], 'workspace-badge-icon')
          icon.setAttribute('aria-hidden', 'true')
          item.append(icon, element('span', copy.badges[id]))
          badges.append(item)
        }
        $('workspace-no-badges').hidden = badges.childElementCount > 0
        badges.hidden = badges.childElementCount === 0
        publicName.checked = p.public_name === true
        oldLanguage = labels[p.language] ? p.language : lang
        language.value = oldLanguage
        if (p.preferred) setPreferred(p.preferred)
        profileCity.sync(p.preferred || preferred)
        profileCity.load()
        $('workspace-profile-content').hidden = false
        feedback(profileStatus, '')
        profileLoaded = true
      }).catch(cause => {
        feedback(profileStatus, error(cause, text.unavailable), 'error')
        profileRetry.hidden = false
      }).finally(() => { profileRequest = null })
      return profileRequest
    }
    profileRetry.addEventListener('click', loadProfile)
    async function saveProfile(control, body, revert, saved) {
      const status = $('workspace-profile-save-status')
      control.disabled = true
      feedback(status, text.loading)
      try {
        await api('./api/profile', { method: 'POST', body })
        feedback(status, copy.savedSettings, 'ok')
        haptic('selection')
        saved?.()
      } catch (cause) {
        revert()
        feedback(status, error(cause, text.unavailable), 'error')
      } finally { control.disabled = false }
    }
    publicName.addEventListener('change', () => {
      const value = publicName.checked
      saveProfile(publicName, { public_name: value }, () => { publicName.checked = !value })
    })
    language.addEventListener('change', () => {
      const value = language.value
      saveProfile(language, { language: value }, () => { language.value = oldLanguage }, () => reloadLanguage(value))
    })

    let current = 0
    let gesture = null
    let holdTimer
    let ignoreClickUntil = 0
    const mark = (visual = current) => {
      nav.style.setProperty('--dock-index', String(current))
      buttons.forEach((node, i) => {
        if (i === current) node.setAttribute('aria-current', 'page')
        else node.removeAttribute('aria-current')
        node.dataset.active = String(i === visual)
      })
    }
    const choose = i => {
      if (i === current || !buttons[i]) return
      haptic('selection')
      selectView(buttons[i].dataset.view)
    }
    function stopGesture() {
      clearTimeout(holdTimer)
      if (!gesture) return
      const pointer = gesture.id
      gesture = null
      ignoreClickUntil = performance.now() + 300
      nav.dataset.dragging = 'false'
      mark()
      if (nav.hasPointerCapture?.(pointer)) nav.releasePointerCapture(pointer)
    }
    function moveBubble(active) {
      const { rect, centers } = active
      const first = centers[0]
      const last = centers[centers.length - 1]
      const x = Math.max(first, Math.min(last, active.x - rect.left))
      const index = centers.reduce((best, center, i) => Math.abs(center - x) < Math.abs(centers[best] - x) ? i : best, 0)
      const y = Math.max(-5, Math.min(5, (active.y - rect.top - rect.height / 2) * .14))
      const stretch = 1 + Math.min(Math.abs(x - centers[index]) / (centers[1] - first), .5) * .24
      nav.style.setProperty('--dock-x', x + 'px')
      nav.style.setProperty('--dock-y', y + 'px')
      nav.style.setProperty('--dock-stretch', String(stretch))
      if (active.dragging && active.index !== index) {
        mark(index)
        haptic('selection')
      }
      active.index = index
    }
    function startDragging(active) {
      if (gesture !== active || active.dragging) return
      clearTimeout(holdTimer)
      moveBubble(active)
      active.dragging = true
      nav.dataset.dragging = 'true'
      mark(active.index)
      haptic('selection')
    }
    buttons.forEach((node, i) => node.addEventListener('click', event => {
      if (event.detail && performance.now() < ignoreClickUntil) return
      choose(i)
    }))
    nav.addEventListener('keydown', event => {
      if (event.key === 'Escape' && gesture) {
        event.preventDefault()
        event.stopPropagation()
        stopGesture()
        return
      }
      const index = buttons.indexOf(document.activeElement)
      if (index < 0 || !['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return
      event.preventDefault()
      event.stopPropagation()
      const count = buttons.length
      const next = event.key === 'Home' ? 0 : event.key === 'End' ? count - 1 : (index + (event.key === 'ArrowRight' ? 1 : count - 1)) % count
      buttons[next].focus()
      choose(next)
    })
    nav.addEventListener('pointerdown', event => {
      if (!event.isPrimary || event.button !== 0 || gesture) return
      ignoreClickUntil = 0
      const rect = nav.getBoundingClientRect()
      const centers = buttons.map(button => {
        const bounds = button.getBoundingClientRect()
        return bounds.left + bounds.width / 2 - rect.left
      })
      const active = { id: event.pointerId, rect, centers, startX: event.clientX, startY: event.clientY, x: event.clientX, y: event.clientY, index: 0, dragging: false }
      gesture = active
      moveBubble(active)
      try { nav.setPointerCapture?.(event.pointerId) } catch {}
      holdTimer = setTimeout(() => startDragging(active), 180)
    })
    nav.addEventListener('pointermove', event => {
      const active = gesture
      if (active?.id !== event.pointerId) return
      active.x = event.clientX
      active.y = event.clientY
      if (Math.hypot(active.x - active.startX, active.y - active.startY) >= 7) startDragging(active)
      if (active.dragging) moveBubble(active)
    })
    nav.addEventListener('pointerup', event => {
      const active = gesture
      if (active?.id !== event.pointerId) return
      active.x = event.clientX
      active.y = event.clientY
      moveBubble(active)
      const { left, right, top, bottom } = active.rect
      const inside = active.x >= left - 24 && active.x <= right + 24 && active.y >= top - 32 && active.y <= bottom + 24
      stopGesture()
      if (inside) choose(active.index)
    })
    const cancelPointer = event => { if (gesture?.id === event.pointerId) stopGesture() }
    nav.addEventListener('pointercancel', cancelPointer)
    nav.addEventListener('lostpointercapture', cancelPointer)
    nav.addEventListener('contextmenu', event => event.preventDefault())
    window.addEventListener('blur', stopGesture)
    window.addEventListener('resize', stopGesture)
    document.addEventListener('visibilitychange', stopGesture)
    return {
      show(view) {
        stopGesture()
        current = Math.max(0, buttons.findIndex(node => node.dataset.view === view))
        mark()
        if (view === 'profile' && !profileLoaded) loadProfile()
        if (view !== 'add' && !pointPanel.hidden) closePoint()
        if (view === 'add' && !addOpened) { addOpened = true; addCity.load() }
      },
    }
  }
})()
