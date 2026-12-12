(() => {
  'use strict'

  const labels = {
    ru: {
      nav: 'Основные разделы', nearby: 'Рядом', discover: 'Мэтч', add: 'Добавить', profile: 'Профиль',
      addTitle: 'Добавить заведение', name: 'Название', done: 'Готово', point: 'Точка заведения на карте',
      setCity: 'Выбери город в профиле или нажми кнопку геолокации', locationCityMissing: 'Не удалось определить город по геопозиции', locationDenied: 'Не удалось получить геопозицию',
      zoomIn: 'Приблизь карту, чтобы поставить точку', pointError: 'Карта не загрузилась. Можно опубликовать без точки', publish: 'Опубликовать',
      addedPlace: 'Заведение добавлено', openPlace: 'Открыть заведение',
      retry: 'Повторить', settings: 'Настройки', publicName: 'Показывать моё имя в отзывах', language: 'Язык интерфейса', languageError: 'Не удалось изменить язык. Попробуй ещё раз',
      achievements: 'Достижения', noBadges: 'Оцени новое место первым или добавь фото к отзыву', level: 'Уровень', ratings: 'Оценок', added: 'Мест добавлено',
      pioneer: 'Первым оценено', city: 'Город', chooseCity: 'Выбери город',
      previous: 'Предыдущая страница', next: 'Следующая страница', noCities: 'Города не найдены',
      savedSettings: 'Сохранено', nextRank: 'Следующий уровень с {n} оценок',
      ranks: ['Новичок', 'Дегустатор', 'Знаток', 'Гуру шаурмы'],
      badges: ['Первооткрыватель', 'Фотоохотник', 'Автор отзывов', 'Знаток меню', 'Путешественник', 'Картограф'],
    },
    en: {
      nav: 'Main sections', nearby: 'Nearby', discover: 'Match', add: 'Add', profile: 'Profile',
      addTitle: 'Add a place', name: 'Name', done: 'Done', point: 'Venue location on the map',
      setCity: 'Choose a city in Profile or tap the location button', locationCityMissing: 'Could not find a city near your location', locationDenied: 'Could not get your location',
      zoomIn: 'Zoom in to place the pin', pointError: 'The map didn’t load. You can publish without a pin', publish: 'Publish',
      addedPlace: 'Place added', openPlace: 'Open place',
      retry: 'Try again', settings: 'Settings', publicName: 'Show my name in reviews', language: 'Interface language', languageError: 'Couldn’t change the language. Try again',
      achievements: 'Achievements', noBadges: 'Be first to rate a place or add a photo to a review', level: 'Level', ratings: 'Ratings', added: 'Places added',
      pioneer: 'First ratings', city: 'City', chooseCity: 'Choose a city',
      previous: 'Previous page', next: 'Next page', noCities: 'No cities found',
      savedSettings: 'Saved', nextRank: 'Next rank at {n} ratings',
      ranks: ['Newcomer', 'Taster', 'Connoisseur', 'Shawarma guru'],
      badges: ['Pioneer', 'Photo hunter', 'Reviewer', 'Menu critic', 'Traveler', 'Mapper'],
    },
    ka: {
      nav: 'მთავარი სექციები', nearby: 'ახლოს', discover: 'სვაიპი', add: 'დამატება', profile: 'პროფილი',
      addTitle: 'ადგილის დამატება', name: 'სახელი', done: 'მზადაა', point: 'ადგილის მდებარეობა რუკაზე',
      setCity: 'აირჩიე ქალაქი პროფილში ან დააჭირე მდებარეობის ღილაკს', locationCityMissing: 'მდებარეობით ქალაქი ვერ განისაზღვრა', locationDenied: 'მდებარეობის მიღება ვერ მოხერხდა',
      zoomIn: 'გაადიდე რუკა წერტილის დასასმელად', pointError: 'რუკა ვერ ჩაიტვირთა. შეგიძლია წერტილის გარეშეც გამოაქვეყნო', publish: 'გამოქვეყნება',
      addedPlace: 'ადგილი დაემატა', openPlace: 'ადგილის გახსნა',
      retry: 'სცადე ხელახლა', settings: 'პარამეტრები', publicName: 'აჩვენე ჩემი სახელი მიმოხილვებში', language: 'ინტერფეისის ენა', languageError: 'ენა ვერ შეიცვალა. სცადე ხელახლა',
      achievements: 'მიღწევები', noBadges: 'პირველმა შეაფასე ადგილი ან მიმოხილვას დაურთე ფოტო', level: 'დონე', ratings: 'შეფასებები', added: 'დამატებული ადგილები',
      pioneer: 'პირველი შეფასება', city: 'ქალაქი', chooseCity: 'აირჩიე ქალაქი',
      previous: 'წინა გვერდი', next: 'შემდეგი გვერდი', noCities: 'ქალაქები არ მოიძებნა',
      savedSettings: 'შენახულია', nextRank: 'შემდეგი დონე: {n} შეფასება',
      ranks: ['დამწყები', 'დეგუსტატორი', 'მცოდნე', 'შაურმის გურუ'],
      badges: ['პირველაღმომჩენი', 'ფოტომონადირე', 'მიმომხილველი', 'მენიუს მცოდნე', 'მოგზაური', 'კარტოგრაფი'],
    },
  }

  window.createShavWorkspace = ({ $, lang, text, api, haptic, feedback, error, openPlace, reloadLanguage, selectView, loadMapLibrary, mapStyle, cityMapFrame, addMapAttribution, createLocateControl, requestUserLocation, nearbyZoom, knownLocationForCity, onCitySaved = () => {} }) => {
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
      if (value?.id === preferred?.id && value?.name === preferred?.name) return
      preferred = value
      for (const refresh of subscribers) refresh()
    }

    function cityPicker(root) {
      let selected = null
      let firstLoad = true
      let requestID = 0
      let data = { cities: [], page: 1, pages: 1 }
      const title = element('span', copy.city, 'workspace-city-label')
      title.id = root.id + '-label'
      const trigger = element('button', undefined, 'workspace-city-trigger')
      trigger.type = 'button'
      trigger.id = root.id + '-trigger'
      const value = element('span')
      value.id = root.id + '-value'
      trigger.append(value)
      const panel = element('div', undefined, 'workspace-city-panel')
      panel.id = root.id + '-list'
      panel.hidden = true
      trigger.setAttribute('aria-labelledby', title.id + ' ' + value.id)
      trigger.setAttribute('aria-controls', panel.id)
      trigger.setAttribute('aria-expanded', 'false')
      const items = element('ul', undefined, 'workspace-city-options')
      const pages = element('div', undefined, 'workspace-city-pages')
      const previous = button('‹', () => load(data.page - 1, true))
      previous.setAttribute('aria-label', copy.previous)
      const next = button('›', () => load(data.page + 1, true))
      next.setAttribute('aria-label', copy.next)
      const page = element('span', '', 'muted-note')
      pages.append(previous, page, next)
      const status = element('p', '', 'form-feedback')
      status.setAttribute('role', 'status')
      let retryPage = 1
      const retry = button(copy.retry, () => load(retryPage, true))
      retry.hidden = true
      panel.append(items, pages, retry)
      root.append(title, trigger, panel, status)
      function toggle(open, focus = false) {
        panel.hidden = !open
        trigger.setAttribute('aria-expanded', String(open))
        if (focus) trigger.focus()
      }
      trigger.addEventListener('click', () => toggle(panel.hidden))
      document.addEventListener('click', event => {
        if (!panel.hidden && !root.contains(event.target)) toggle(false)
      })
      root.addEventListener('keydown', event => {
        if (panel.hidden) return
        if (event.key === 'Escape') {
          event.preventDefault()
          event.stopPropagation()
          toggle(false, true)
        } else if (['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) {
          const options = [...items.querySelectorAll('button')]
          if (!options.length || (event.target !== trigger && !items.contains(event.target))) return
          event.preventDefault()
          event.stopPropagation()
          const index = options.indexOf(document.activeElement)
          const target = event.key === 'Home' ? 0 : event.key === 'End' ? options.length - 1
            : event.key === 'ArrowDown' ? Math.min(options.length - 1, index + 1) : index < 0 ? options.length - 1 : Math.max(0, index - 1)
          options[target].focus()
        }
      })
      const draw = () => {
        const available = new Map()
        for (const entry of data.cities) available.set(entry.id, entry)
        if (selected?.id && !available.has(selected.id)) available.set(selected.id, selected)
        if (preferred?.id && !available.has(preferred.id)) available.set(preferred.id, preferred)
        value.textContent = selected?.name || copy.chooseCity
        items.replaceChildren()
        for (const city of available.values()) {
          const row = element('li')
          const option = element('button', city.name, 'workspace-city-option')
          option.type = 'button'
          if (city.id === selected?.id) option.setAttribute('aria-current', 'true')
          option.addEventListener('click', () => choose(city))
          row.append(option)
          items.append(row)
        }
        pages.hidden = data.pages < 2
        page.textContent = data.page + ' / ' + data.pages
        previous.disabled = data.page <= 1
        next.disabled = data.page >= data.pages
      }
      draw()
      subscribers.add(draw)
      async function load(pageNumber = 1, focus = false) {
        const id = ++requestID
        retryPage = pageNumber
        retry.hidden = true
        try {
          feedback(status, text.loading)
          const result = await api('./api/cities', { search: { page: String(pageNumber) } })
          if (id !== requestID) return
          data = result
          if (firstLoad) {
            firstLoad = false
            if (!preferred && data.preferred) setPreferred(data.preferred)
            if (!selected) selected = preferred
          }
          draw()
          feedback(status, items.childElementCount ? '' : copy.noCities)
          if (focus && !panel.hidden) items.querySelector('button')?.focus()
        } catch (cause) {
          if (id !== requestID) return
          feedback(status, error(cause, text.unavailable), 'error')
          retry.hidden = false
          if (focus && !panel.hidden) retry.focus()
        }
      }
      async function choose(city) {
        toggle(false)
        if (city.id === selected?.id) { trigger.focus(); return }
        const old = selected
        selected = city
        draw()
        trigger.disabled = true
        feedback(status, text.loading)
        try {
          await api('./api/city', { method: 'POST', body: { city_id: city.id } })
        } catch (cause) {
          selected = old
          draw()
          feedback(status, error(cause, text.unavailable), 'error')
          return
        } finally {
          trigger.disabled = false
          if (document.activeElement === document.body && !root.closest('[hidden]')) trigger.focus()
        }
        setPreferred(city)
        feedback(status, copy.savedSettings, 'ok')
        onCitySaved(city)
        haptic('selection')
      }
      return {
        load,
        sync: city => { selected = city || null; draw() },
      }
    }

    const profileCity = cityPicker($('workspace-profile-cities'))
    let addReady = false
    let addLoading = false
    let profileLoaded = false
    let profileRequest
    let addedID = 0
    const addForm = $('workspace-add-form')
    const addStatus = $('workspace-add-status')
    const publish = addForm.querySelector('[type="submit"]')
    const pointPanel = $('workspace-point-panel')
    const pointMapNode = $('workspace-point-map')
    const pointStatus = $('workspace-point-status')
    const pointPin = $('workspace-point-pin')
    const pointActions = $('workspace-point-actions')
    const retryPoint = $('workspace-retry-point')
    pointMapNode.setAttribute('aria-label', copy.point)
    const cityLabel = $('workspace-point-city')
    let formCity = null
    let locationBusy = false
    let selectedPoint = null
    let pointMap = null
    let mapAttempt = 0
    let mapTimer
    let publishing = false

    function showFormCity(city) {
      formCity = city
      cityLabel.textContent = city?.name || ''
      cityLabel.hidden = !city
    }

    subscribers.add(() => {
      if (preferred?.id === formCity?.id) return
      showFormCity(preferred)
      selectedPoint = null
      if (!$('add-view').hidden) {
        closePoint()
        showPoint()
      }
    })

    async function openAdd() {
      if (addReady || preferred) { showPoint(); return }
      if (addLoading) return
      addLoading = true
      feedback(addStatus, text.loading)
      try {
        const result = await api('./api/cities')
        if (!preferred && result.preferred) setPreferred(result.preferred)
        addReady = true
        feedback(addStatus, '')
      } catch {
        feedback(addStatus, text.unavailable, 'error')
      } finally {
        addLoading = false
        if (!$('add-view').hidden) showPoint()
      }
    }

    function pointFeedback(message, state) {
      feedback(pointStatus, message, state)
      pointActions.hidden = !message
    }

    function syncPoint() {
      pointPin.classList.toggle('is-selected', Boolean(selectedPoint))
      pointFeedback(!formCity ? copy.setCity : pointMap?.getZoom() < 13 ? copy.zoomIn : '')
    }

    function closePoint() {
      mapAttempt++
      clearTimeout(mapTimer)
      pointMap?.remove()
      pointMap = null
      locationBusy = false
      if (!publishing) publish.disabled = false
      pointPanel.hidden = true
    }

    async function showPoint() {
      if (pointMap || !pointPanel.hidden || !loadMapLibrary) return
      const attempt = ++mapAttempt
      const cityID = formCity?.id
      pointPanel.hidden = false
      retryPoint.hidden = true
      pointPin.setAttribute('hidden', '')
      const fail = () => {
        if (attempt !== mapAttempt) return
        mapAttempt++
        clearTimeout(mapTimer)
        pointMap?.remove()
        pointMap = null
        selectedPoint = null
        locationBusy = false
        if (!publishing) publish.disabled = false
        pointPin.setAttribute('hidden', '')
        retryPoint.hidden = false
        pointFeedback(copy.pointError, 'error')
      }
      pointFeedback(text.loading)
      mapTimer = setTimeout(fail, 12000)
      try {
        const [gl, { places }, known] = await Promise.all([
          loadMapLibrary(),
          selectedPoint || !cityID ? { places: [] } : api('./api/places', { search: { city: String(cityID) } }).catch(() => ({ places: [] })),
          !selectedPoint && cityID && cityID === preferred?.id ? knownLocationForCity(formCity) : null,
        ])
        if (attempt !== mapAttempt) return
        const frame = !selectedPoint && !known ? cityMapFrame(gl, places || []) : null
        const map = new gl.Map({
          container: pointMapNode,
          style: mapStyle(),
          ...(selectedPoint ? { center: [selectedPoint.lon, selectedPoint.lat], zoom: 16 }
            : known ? { center: [known.longitude, known.latitude], zoom: nearbyZoom }
              : frame?.options || { center: [10, 40], zoom: 2 }),
          dragRotate: false,
          pitchWithRotate: false,
          touchPitch: false,
          scrollZoom: false,
          attributionControl: false,
        })
        pointMap = map
        frame?.fit(map)
        map.touchZoomRotate.disableRotation()
        map.addControl(createLocateControl(async button => {
          if (!ready || locationBusy || publishing) return
          locationBusy = true
          publish.disabled = true
          button.classList.add('is-busy')
          button.setAttribute('aria-busy', 'true')
          haptic('selection')
          const current = () => attempt === mapAttempt
          try {
            const coords = await requestUserLocation()
            if (!current()) return
            if (!coords) { pointFeedback(copy.locationDenied, 'error'); return }
            const { latitude: lat, longitude: lon } = coords
            const nearby = await api('./api/nearby', { method: 'POST', body: { lat, lon, keep_city: true } })
            if (!current()) return
            const place = (nearby.places || []).find(p => Number.isFinite(p.distance_m))
            if (!place) { pointFeedback(copy.locationCityMissing, 'error'); return }
            const city = await api('./api/place', { search: { id: String(place.id) } })
            if (!current()) return
            if (!city.city_id || !city.city) { pointFeedback(copy.locationCityMissing, 'error'); return }
            feedback(addStatus, '')
            showFormCity({ id: city.city_id, name: city.city })
            map.stop()
            choosing = false
            selectedPoint = null
            map.jumpTo({ center: [lon, lat], zoom: nearbyZoom })
            syncPoint()
          } catch (cause) {
            if (current()) pointFeedback(error(cause, text.unavailable), 'error')
          } finally {
            if (current()) {
              locationBusy = false
              publish.disabled = false
              button.classList.remove('is-busy')
              button.removeAttribute('aria-busy')
            }
          }
        }), 'bottom-right')
        map.addControl(new gl.NavigationControl({ showCompass: false }), 'bottom-right')
        addMapAttribution(gl, map, 'bottom-left')
        const canvas = map.getCanvas()
        canvas.setAttribute('aria-label', copy.point)
        let ready = false
        let choosing = false
        const selectCenter = () => {
          if (!ready || attempt !== mapAttempt) return
          if (publishing) { choosing = false; return }
          if (formCity && map.getZoom() >= 13 && (choosing || selectedPoint)) {
            const { lat, lng } = map.getCenter().wrap()
            selectedPoint = { lat, lon: lng }
          } else if (map.getZoom() < 13) {
            selectedPoint = null
          }
          choosing = false
          syncPoint()
        }
        map.on('webglcontextlost', fail)
        map.once('load', () => {
          if (attempt !== mapAttempt) return
          ready = true
          clearTimeout(mapTimer)
          pointPin.removeAttribute('hidden')
          syncPoint()
        })
        map.on('dragstart', () => { choosing = true })
        map.on('moveend', selectCenter)
        map.on('click', event => {
          if (!ready || map.getZoom() < 13 || publishing) return
          choosing = true
          map.jumpTo({ center: event.lngLat })
          selectCenter()
        })
        canvas.addEventListener('keydown', event => {
          if (!event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey && event.key.startsWith('Arrow')) choosing = true
        }, { capture: true })
      } catch {
        fail()
      }
    }

    retryPoint.addEventListener('click', () => { closePoint(); showPoint() })
    const addName = $('workspace-add-name')
    const nameDone = $('workspace-name-done')
    nameDone.setAttribute('aria-label', copy.done)
    nameDone.addEventListener('pointerdown', event => {
      if (document.activeElement === addName) event.preventDefault()
    })
    nameDone.addEventListener('click', () => {
      addName.blur()
      nameDone.blur()
    })
    addName.addEventListener('keydown', event => {
      if (event.key !== 'Enter' || event.isComposing || event.keyCode === 229) return
      event.preventDefault()
      addName.blur()
    })

    addForm.addEventListener('submit', async event => {
      event.preventDefault()
      if (publish.disabled) return
      const cityID = formCity?.id
      const name = addName.value.trim()
      if (!cityID) {
        if (pointPanel.hidden) feedback(addStatus, copy.setCity, 'error')
        else pointFeedback(copy.setCity, 'error')
        pointMapNode.querySelector('.map-locate')?.focus()
        return
      }
      if (!name) return
      pointMap?.stop()
      const body = { city_id: cityID, name }
      if (selectedPoint) Object.assign(body, selectedPoint, { confirmed_point: true })
      publishing = true
      publish.disabled = true
      feedback(addStatus, text.loading)
      $('workspace-open-added').hidden = true
      try {
        const result = await api('./api/places', { method: 'POST', body })
        addedID = Number(result.id)
        addName.value = ''
        selectedPoint = null
        if (pointMap) syncPoint()
        $('workspace-open-added').hidden = !addedID
        profileLoaded = false
        haptic('notification', 'success')
        feedback(addStatus, copy.addedPlace, 'ok')
      } catch (cause) { feedback(addStatus, error(cause, text.unavailable), 'error') }
      finally { publishing = false; publish.disabled = false }
    })
    $('workspace-open-added').addEventListener('click', () => openPlace(addedID))

    const profileStatus = $('workspace-profile-status')
    const profileRetry = $('workspace-profile-retry')
    const publicName = $('workspace-public-name')
    function loadProfile() {
      if (profileRequest) return profileRequest
      profileRetry.hidden = true
      feedback(profileStatus, text.loading)
      profileRequest = api('./api/profile').then(p => {
        const rank = copy.ranks[p.rank] ? p.rank : 0
        const count = p.ratings_count ?? 0
        $('workspace-profile-level').textContent = copy.level + ' ' + (rank + 1)
        $('workspace-profile-rank').textContent = copy.ranks[rank]
        $('workspace-profile-content').dataset.rank = String(rank)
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
        const icons = [
          'M12 2.5a9.5 9.5 0 1 0 0 19 9.5 9.5 0 0 0 0-19ZM15.7 8.3l-2 5.4-5.4 2 2-5.4 5.4-2Z',
          'M3.5 7.5h4l1.6-2.3h5.8l1.6 2.3h4v11.3h-17V7.5Zm11.7 5.5a3.2 3.2 0 1 1-6.4 0 3.2 3.2 0 0 1 6.4 0Z',
          'M12 19h8M4 19l1-4L15 5a2.1 2.1 0 1 1 3 3L8 18l-4 1Zm9-12 4 4',
          'M5 4v5a3 3 0 0 0 6 0V4M8 4v16M18 4c-2 1.8-3 4.4-3 7h3m0-7v16',
          'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM3 12h18M12 3c2 2.4 3 5.7 3 9s-1 6.6-3 9c-2-2.4-3-5.7-3-9s1-6.6 3-9Z',
          'M18.8 9.8c0 4.9-6.8 10.2-6.8 10.2S5.2 14.7 5.2 9.8a6.8 6.8 0 1 1 13.6 0ZM14.4 10a2.4 2.4 0 1 1-4.8 0 2.4 2.4 0 0 1 4.8 0Z',
        ]
        badges.replaceChildren()
        for (const id of new Set(Array.isArray(p.badges) ? p.badges : [])) {
          if (!copy.badges[id]) continue
          const item = element('li', undefined, 'workspace-badge')
          const svgNS = 'http://www.w3.org/2000/svg'
          const icon = document.createElementNS(svgNS, 'svg')
          icon.classList.add('workspace-badge-icon')
          icon.setAttribute('viewBox', '0 0 24 24')
          icon.setAttribute('aria-hidden', 'true')
          const path = document.createElementNS(svgNS, 'path')
          path.setAttribute('d', icons[id])
          icon.append(path)
          item.append(icon, element('span', copy.badges[id]))
          badges.append(item)
        }
        $('workspace-no-badges').hidden = badges.childElementCount > 0
        badges.hidden = badges.childElementCount === 0
        publicName.checked = p.public_name === true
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
    async function saveProfile(control, body, revert) {
      const status = $('workspace-profile-save-status')
      control.disabled = true
      feedback(status, text.loading)
      try {
        await api('./api/profile', { method: 'POST', body })
        feedback(status, copy.savedSettings, 'ok')
        haptic('selection')
      } catch (cause) {
        revert()
        feedback(status, error(cause, text.unavailable), 'error')
      } finally { control.disabled = false }
    }
    publicName.addEventListener('change', () => {
      const value = publicName.checked
      saveProfile(publicName, { public_name: value }, () => { publicName.checked = !value })
    })
    const languageMenu = $('workspace-language-menu')
    const languageTrigger = $('workspace-language-trigger')
    const languageStatus = $('workspace-language-status')
    const languageOptions = [...languageMenu.querySelectorAll('button[data-language]')]
    $('workspace-language-value').textContent = lang.toUpperCase()
    for (const option of languageOptions) {
      if (option.dataset.language === lang) {
        languageTrigger.setAttribute('aria-label', copy.language + ': ' + option.textContent)
        option.setAttribute('aria-current', 'true')
      }
      option.addEventListener('click', async () => {
        const value = option.dataset.language
        if (value === lang) {
          languageMenu.open = false
          languageTrigger.focus()
          return
        }
        languageOptions.forEach(choice => { choice.disabled = true })
        feedback(languageStatus, text.loading)
        try {
          await api('./api/profile', { method: 'POST', body: { language: value } })
          haptic('selection')
          reloadLanguage(value)
        } catch (cause) {
          feedback(languageStatus, error(cause, copy.languageError), 'error')
        } finally {
          languageOptions.forEach(choice => { choice.disabled = false })
        }
      })
    }
    document.addEventListener('click', event => {
      if (languageMenu.open && !languageMenu.contains(event.target)) languageMenu.open = false
    })
    languageMenu.addEventListener('keydown', event => {
      if (event.key !== 'Escape' || !languageMenu.open) return
      event.preventDefault()
      event.stopPropagation()
      languageMenu.open = false
      languageTrigger.focus()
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
        languageMenu.hidden = view !== 'profile'
        if (languageMenu.hidden) languageMenu.open = false
        if (view === 'profile' && !profileLoaded) loadProfile()
        if (view !== 'add' && !pointPanel.hidden) closePoint()
        if (view === 'add') openAdd()
      },
    }
  }
})()
