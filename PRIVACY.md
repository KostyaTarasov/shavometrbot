# Политика обработки данных @shavometrbot

## Русский

**Что хранит бот:**
- Твой Telegram ID, имя (`first_name`) и `username` из профиля Telegram, выбранный язык интерфейса (`ru`, `en`, `ka`), настройку показа имени первооткрывателя (по умолчанию выключена) и метку источника первого перехода.
- Даты дней активности без времени и содержимого сообщений.
- Список подтверждённых геопозицией городов, сохранённые заведения («Хочу попробовать») и последнюю отправленную точку (только для кнопки «Добавить заведение здесь» и продолжения незавершённого шага диалога).
- Твои оценки заведений и блюд, тексты отзывов, идентификаторы фотографий в Telegram (`file_id`) и отправленные жалобы.

**Что бот не хранит:**
- Историю перемещений, номер телефона, сообщения вне шагов диалога и сами файлы фотографий на сервере бота.

**Передача внешним сервисам (без твоего Telegram ID и имени):**
- Координаты или введённый адрес передаются в OpenStreetMap Nominatim для определения города и поиска адреса.
- Название, город и координаты заведения передаются в Google Places API для показа актуального рейтинга и среднего чека Google.

**Удаление данных:**
- Отправь боту команду `/delete_me` (или нажми кнопку удаления в `/privacy`) и подтверди действие. Профиль, активность, города, сохранённые места, последняя точка, жалобы, оценки, отзывы и привязки к фото удаляются сразу. Добавленные в общий каталог карточки заведений и блюд остаются обезличенными.

---

## English

**What the bot stores:**
- Telegram ID, `first_name`, `username`, selected interface language (`ru`, `en`, `ka`), optional pioneer-name visibility (off by default), and first-visit referral tag.
- Active calendar dates (without timestamps or message history).
- Confirmed cities, saved "Want to try" places, and only the latest shared point (used for "Add place here" and active dialog steps).
- Your ratings, short reviews, Telegram photo identifiers (`file_id`), and submitted reports.

**What the bot does not store:**
- Location history, phone numbers, free-text chat history, or raw photo files on its own servers.

**Third-party services (without your Telegram ID or name):**
- Coordinates or typed addresses are sent to OpenStreetMap Nominatim to resolve cities and addresses.
- Place name, city, and coordinates are sent to Google Places API to display live Google ratings and price ranges.

**Deleting your data:**
- Send `/delete_me` (or use the delete button in `/privacy`) in the bot and confirm. Your profile, activity, confirmed cities, saved places, last point, reports, ratings, reviews, and photo references are deleted immediately. Public places and dishes added to the catalog remain anonymized.

---

## ქართული

**რას ინახავს ბოტი:**
- Telegram ID-ს, სახელს (`first_name`), `username`-ს, არჩეულ ენას (`ru`, `en`, `ka`), პირველაღმომჩენის სახელის ჩვენების პარამეტრს (ნაგულისხმევად გამორთულია) და პირველი გადასვლის წყაროს.
- აქტივობის თარიღებს დროისა და შეტყობინებების შინაარსის გარეშე.
- დადასტურებულ ქალაქებს, შენახულ ობიექტებს («მინდა გავსინჯო») და მხოლოდ ბოლოს გაგზავნილ წერტილს («ობიექტის დამატება აქ» ღილაკისა და მიმდინარე დიალოგისთვის).
- თქვენს შეფასებებს, მიმოხილვებს, Telegram-ის ფოტოს იდენტიფიკატორებს (`file_id`) და საჩივრებს.

**რას არ ინახავს ბოტი:**
- გადაადგილების ისტორიას, ტელეფონის ნომერს, მიმოწერას და ფოტოფაილებს საკუთარ სერვერზე.

**გარე სერვისები (თქვენი Telegram ID-ისა და სახელის გარეშე):**
- კოორდინატები ან მისამართი იგზავნება OpenStreetMap Nominatim-ში ქალაქისა და მისამართის განსაზღვრისთვის.
- ობიექტის სახელი, ქალაქი და კოორდინატები იგზავნება Google Places API-ში Google-ის რეიტინგისა და საშუალო ჩეკის საჩვენებლად.

**მონაცემების წაშლა:**
- გაგზავნეთ `/delete_me` (ან გამოიყენეთ წაშლის ღილაკი `/privacy`-ში) და დაადასტურეთ. პროფილი, აქტივობა, ქალაქები, შენახული ობიექტები, ბოლო წერტილი, საჩივრები, შეფასებები, მიმოხილვები და ფოტოს ბმულები მაშინვე წაიშლება. კატალოგში დამატებული ობიექტები და კერძები რჩება ანონიმურად.
