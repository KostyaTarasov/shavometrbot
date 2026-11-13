# Политика обработки данных @shavometrbot

## Русский

**Что хранит бот (сервер в США):**
- Твой Telegram ID, имя (`first_name`) и `username` из профиля Telegram, выбранный язык интерфейса (`ru`, `en`, `ka`), настройку показа твоего имени в отзывах и строке первооткрывателя (по умолчанию выключена — отзывы подписываются «Гость») и метку источника первого перехода.
- Даты дней активности без времени и содержимого сообщений; в технических JSON-логах хранятся `user_id` и типы событий без текстов и координат до ротации (3 файла по 5 МБ).
- Список подтверждённых геопозицией городов, сохранённые заведения («Хочу попробовать») и только последнюю отправленную точку (для кнопки «Добавить заведение здесь» и незавершённого шага диалога).
- Твои оценки заведений и блюд, тексты отзывов, идентификаторы фотографий в Telegram (`file_id`) и отправленные жалобы.

**Что бот не хранит:**
- Историю перемещений, номер телефона, сообщения вне шагов диалога и сами файлы фотографий на сервере бота.

**Отзывы, фото и модерация:**
- Отправляя отзыв или фото, ты даёшь неисключительное право показывать их в карточках бота до удаления тобой или модератором. Пожаловаться на некорректный отзыв, фото или карточку можно кнопкой «🚩 Пожаловаться» — модераторы получают уведомление и рассматривают жалобу.

**Передача внешним сервисам (без твоего Telegram ID и имени):**
- Для определения города координаты округляются до ~1 км (`0.01°`) и передаются в OpenStreetMap Nominatim; введённый текстом адрес также ищется через Nominatim.
- При включённой интеграции Google Places API туда передаются только название и координаты заведения (не пользователя).

**Удаление данных:**
- Отправь команду `/delete_me` (или нажми кнопку удаления в `/privacy`) и подтверди действие. Профиль, активность, города, сохранённые места, последняя точка, жалобы, оценки, отзывы и привязки к фото удаляются сразу. Добавленные в общий каталог карточки заведений и блюд остаются обезличенными.

---

## English

**What the bot stores (server located in the USA):**
- Your Telegram ID, `first_name`, `username`, selected interface language (`ru`, `en`, `ka`), optional visibility of your name in reviews and the pioneer badge (off by default — reviews appear as "Guest"), and first-visit referral tag.
- Active calendar dates without timestamps or message text; technical JSON logs retain `user_id` and event types without message contents or coordinates until rotation (3 files × 5 MB).
- Confirmed cities, saved "Want to try" places, and only the latest shared point (used for "Add place here" and active dialog steps).
- Your ratings, short reviews, Telegram photo identifiers (`file_id`), and submitted reports.

**What the bot does not store:**
- Location history, phone numbers, free-text chat history, or raw photo files on its own servers.

**Reviews, photos, and moderation:**
- By submitting a review or photo, you grant a non-exclusive right to display it on place and dish cards inside the bot until you delete your data or a moderator hides it. Use the "🚩 Report" button on any card to notify moderators of inappropriate content.

**Third-party services (without your Telegram ID or name):**
- For city detection, coordinates are rounded to ~1 km (`0.01°`) before calling OpenStreetMap Nominatim; typed addresses are also resolved via Nominatim.
- When Google Places API integration is enabled, only the place's name and coordinates (never user data) are sent to Google.

**Deleting your data:**
- Send `/delete_me` (or use the delete button in `/privacy`) and confirm. Your profile, activity, confirmed cities, saved places, last point, reports, ratings, reviews, and photo references are deleted immediately. Public places and dishes added to the catalog remain anonymized.

---

## ქართული

**რას ინახავს ბოტი (სერვერი მდებარეობს აშშ-ში):**
- თქვენს Telegram ID-ს, სახელს (`first_name`), `username`-ს, არჩეულ ენას (`ru`, `en`, `ka`), მიმოხილვებსა და პირველაღმომჩენის ველში სახელის ჩვენების პარამეტრს (ნაგულისხმევად გამორთულია — ჩანს «სტუმარი») და პირველი გადასვლის წყაროს.
- აქტივობის თარიღებს დროისა და შეტყობინებების გარეშე; ტექნიკურ JSON-ლოგებში ინახება მხოლოდ `user_id` და მოვლენის ტიპი როტაციამდე (3 ფაილი × 5 მბ).
- დადასტურებულ ქალაქებს, შენახულ ობიექტებს («მინდა გავსინჯო») და მხოლოდ ბოლოს გაგზავნილ წერტილს («ობიექტის დამატება აქ» ღილაკისა და მიმდინარე დიალოგისთვის).
- თქვენს შეფასებებს, მიმოხილვებს, Telegram-ის ფოტოს იდენტიფიკატორებს (`file_id`) და საჩივრებს.

**რას არ ინახავს ბოტი:**
- გადაადგილების ისტორიას, ტელეფონის ნომერს, მიმოწერას და ფოტოფაილებს საკუთარ სერვერზე.

**მიმოხილვები, ფოტოები და მოდერაცია:**
- მიმოხილვის ან ფოტოს გაგზავნით გასცემთ არაექსკლუზიურ უფლებას მისი ბოტის ბარათებზე ჩვენებისთვის წაშლამდე ან მოდერაციამდე. დარღვევის შესახებ შეგიძლიათ შეატყობინოთ მოდერატორებს ღილაკით «🚩 გასაჩივრება».

**გარე სერვისები (თქვენი Telegram ID-ისა და სახელის გარეშე):**
- ქალაქის განსაზღვრისას კოორდინატები მრგვალდება ~1 კმ-მდე (`0.01°`) და იგზავნება OpenStreetMap Nominatim-ში; მისამართის ძიებაც სრულდება Nominatim-ით.
- Google Places API-ის ჩართვის შემთხვევაში იგზავნება მხოლოდ ობიექტის სახელი და კოორდინატები.

**მონაცემების წაშლა:**
- გაგზავნეთ `/delete_me` (ან გამოიყენეთ წაშლის ღილაკი `/privacy`-ში) და დაადასტურეთ. პროფილი, აქტივობა, ქალაქები, შენახული ობიექტები, ბოლო წერტილი, საჩივრები, შეფასებები, მიმოხილვები და ფოტოს ბმულები მაშინვე წაიშლება. კატალოგში დამატებული ობიექტები და კერძები რჩება ანონიმურად.
