# Политика обработки данных @shavometrbot

## Русский

Редакция от 16 ноября 2026 года. Эта политика действует вместо стандартной политики Telegram для ботов. Бот создан независимым разработчиком, Telegram за него не отвечает. Бот не продаёт данные и не передаёт их рекламным сетям.

**Оператор данных.** Константин Александрович Тарасов. Для запросов о доступе, исправлении и удалении данных пиши на [k.a.tarasov@yandex.ru](mailto:k.a.tarasov@yandex.ru).

В карточке из OpenStreetMap видна дата самой ранней из оставшихся оценок заведения. Эта дата показывается отдельно от имени автора.

**Поиск рядом.** Бот использует геопозицию, чтобы найти заведения в своей базе. Для повторного поиска и просмотра результатов точка хранится только в памяти сервера до 10 минут. Команда `/cancel` очищает её сразу. Если Telegram присылает точку с инлайн-запросом, бот использует её только для ответа. Для поиска без геопозиции можно выбрать город или ввести название заведения.

**Карта мест.** Подложка и скрипты загружаются браузером с OpenFreeMap, jsDelivr и Telegram, поэтому этим сервисам виден IP-адрес зрителя. По запрошенным фрагментам можно определить область, которую показывает карта. Кнопка «Показать меня» запрашивает доступ к геопозиции и показывает точку на устройстве. Точные координаты этой точки бот не отправляет OpenFreeMap. Ссылка «Пешком» передаёт внешним картам только точку заведения. Старт маршрута карты запрашивают отдельно.

**Каталог.** Бот запоминает выбранный город для следующих поисков и добавлений. Черновик добавления хранится в памяти до 10 минут после последнего шага. После подтверждения адрес и точка заведения становятся публичными. Добавляй только публичные адреса и точки заведений. Бот не отправляет пользовательские координаты или адреса в Nominatim. Nominatim используется при отдельном импорте каталога для определения города по публичной точке. Ссылки на карты открывают внешний сервис по нажатию.

**Другие данные.** Для работы каталога, профиля, модерации и статистики бот хранит Telegram ID, имя и username, язык, настройки показа имени, источник первого перехода, сохранённые места, разовые напоминания об оценке (до отправки, отмены или оценки заведения), оценки, отзывы, идентификаторы фото и жалобы. Имя в отзывах, у первооткрывателя и в списке авторов города показывается по твоему выбору. При включённом показе имени рядом с ним отображаются полученные в боте значки достижений, а в списке авторов — число твоих оценок в этом городе. Бот хранит дни активности и время отдельных событий. Для суточного лимита бот записывает Telegram ID и время каждой новой оценки, правки цены блюда и добавления или замены фото в отзыве. Запись о времени удалённой оценки учитывается в лимите 24 часа с момента оценки. Дни активности, события и жалобы удаляются через 30 дней. Чтобы поздравление с бейджем не повторялось, бот хранит отметку об уведомлении до удаления аккаунта. Технические логи с Telegram ID сохраняются до ротации, максимум три файла по 5 МБ. Telegram обрабатывает сообщения и вложения по своей [политике](https://telegram.org/privacy).

**Хранение.** Данные хранятся на сервере Google Cloud. Диск сервера и его снимки шифруются в состоянии покоя. Снимки диска хранятся до 7 дней и могут содержать данные, уже удалённые из базы. Данные профиля и связанные записи хранятся в рабочей базе до удаления профиля. Администратор использует данные жалоб для модерации.

**Удаление.** Кнопка «🗑 Удалить оценку» в карточке удаляет твою оценку вместе с отзывом и фото. Команда `/delete_me` удаляет профиль и связанные записи из рабочей базы. Опубликованные карточки заведений и блюд остаются в каталоге без связи с твоим профилем. Технические логи очищаются по ротации. Сообщениями в чате можно управлять в Telegram.

**Отзывы и фото.** Отправляя отзыв или фото, ты даёшь неисключительное право показывать их в карточках бота до удаления тобой или модератором. Через «🚩 Пожаловаться» можно сообщить модераторам о проблеме с карточкой, отзывом или фото.

**Твои права.** Ты можешь запросить копию своих данных, исправить неточные, возразить против обработки или отозвать согласие, написав оператору. Ответ придёт не позднее 30 календарных дней. Если считаешь, что твои права нарушены, можешь обратиться в орган по защите персональных данных своей страны.

## English

Effective 16 November 2026. This policy applies instead of Telegram’s standard bot policy. The bot is made by an independent developer, and Telegram is not responsible for it. The bot does not sell data or pass it to ad networks.

**Data controller.** Konstantin Aleksandrovich Tarasov. To request access, correction or deletion of your data, email [k.a.tarasov@yandex.ru](mailto:k.a.tarasov@yandex.ru).

An OpenStreetMap place card shows the date of the earliest remaining rating of the place. The date is shown separately from the author’s name.

**Nearby search.** The bot uses your location to find places in its database. To let you search again and browse results, it keeps the point in server memory for up to 10 minutes. The `/cancel` command clears it immediately. If Telegram sends a location with an inline query, the bot uses it for that response only. You can also choose a city or search by name.

**Map of places.** The map background and scripts load in your browser from OpenFreeMap, jsDelivr and Telegram, so these services see the viewer’s IP address. The requested map tiles can reveal the area on screen. The “Show my location” button requests location access and displays your position on your device. The bot does not send the exact position to OpenFreeMap. The walking link sends only the destination pin to an external maps service, which asks for the starting point separately.

**Catalog.** The bot remembers your chosen city for future searches and submissions. A draft stays in memory for up to 10 minutes after the last step. When you confirm publication, the place’s address and pin become public. Submit only public addresses and business locations. The bot does not send user coordinates or addresses to Nominatim. A separate catalog import uses Nominatim to identify a city from a public point. Map links open an external service when tapped.

**Other data.** To run the catalog, profiles, moderation and statistics, the bot stores Telegram ID, name and username, language, name visibility settings, initial referral source, saved places, one-off rating reminders (until sent, cancelled, or you rate the place), ratings, reviews, photo identifiers and reports. You can choose whether to show your name in reviews, pioneer badges and the city authors list. When name display is enabled, achievement badges earned in the bot appear next to your name, and the city authors list also shows the number of your ratings in the city. The bot stores active dates and timestamps for individual events. To enforce the daily limit, it records the Telegram ID and time of each new rating, dish price edit, and addition or replacement of a review photo. A deleted rating still counts toward the limit for 24 hours from when you rated. Active dates, events and reports are deleted after 30 days. The bot keeps a record of badge notifications until you delete your account to prevent repeat messages. Technical logs with Telegram IDs are retained until rotation, up to three files of 5 MB each. Telegram handles messages and attachments under its own [policy](https://telegram.org/privacy).

**Storage.** Data is stored on a Google Cloud server. The server disk and its snapshots are encrypted at rest. Disk snapshots are kept for up to 7 days and may contain data already deleted from the database. Profile data and associated records stay in the live database until you delete your profile. The administrator uses reports for moderation.

**Deletion.** The “🗑 Delete rating” button on a card deletes your rating together with its review and photo. The `/delete_me` command removes your profile and related records from the live database. Published place and dish cards stay in the catalog without a link to your profile. Technical logs are removed on rotation. You can manage chat messages in Telegram.

**Reviews and photos.** By submitting a review or photo, you grant a non-exclusive right to display it on the bot’s cards until you delete it or a moderator removes it. Use “🚩 Report” to flag an issue with a card, review or photo to the moderators.

**Your rights.** You can ask for a copy of your data, correction of inaccurate data, objection to processing or withdrawal of consent by writing to the controller. You will get a reply within 30 calendar days. If you believe your rights were violated, you can contact the data protection authority in your country.

## ქართული

რედაქცია 2026 წლის 16 ნოემბრიდან. ეს პოლიტიკა მოქმედებს Telegram-ის ბოტების სტანდარტული პოლიტიკის ნაცვლად. ბოტი დამოუკიდებელმა დეველოპერმა შექმნა, Telegram მასზე პასუხს არ აგებს. ბოტი მონაცემებს არ ყიდის და სარეკლამო ქსელებს არ გადასცემს.

**მონაცემთა დამუშავებისთვის პასუხისმგებელი პირი.** კონსტანტინ ალექსანდროვიჩ ტარასოვი. მონაცემებზე წვდომის, მათი გასწორების ან წაშლის მოთხოვნისთვის მოგვწერეთ მისამართზე [k.a.tarasov@yandex.ru](mailto:k.a.tarasov@yandex.ru).

OpenStreetMap-იდან დამატებული ობიექტის ბარათზე ჩანს დარჩენილი შეფასებებიდან ყველაზე ადრეულის თარიღი. თარიღი ავტორის სახელისგან ცალკე ჩანს.

**ახლომდებარე ობიექტების ძიება.** ბოტი თქვენს მდებარეობას საკუთარ ბაზაში ობიექტების მოსაძებნად იყენებს. განმეორებითი ძიებისა და შედეგების სანახავად წერტილი სერვერის მეხსიერებაში მაქსიმუმ 10 წუთით ინახება. ბრძანება `/cancel` მას მაშინვე შლის. თუ Telegram მდებარეობას ინლაინ მოთხოვნასთან ერთად აგზავნის, ბოტი მას მხოლოდ ამ პასუხისთვის იყენებს. შეგიძლიათ აირჩიოთ ქალაქი ან მოძებნოთ ობიექტი სახელით.

**ობიექტების რუკა.** რუკის ფონი და სკრიპტები ბრაუზერში OpenFreeMap-იდან, jsDelivr-იდან და Telegram-იდან იტვირთება, ამიტომ ამ სერვისებს მნახველის IP-მისამართი ჩანს. მოთხოვნილი ფრაგმენტებით შეიძლება ეკრანზე ნაჩვენები არეალის დადგენა. ღილაკი „ჩემი მდებარეობა“ მდებარეობაზე წვდომას ითხოვს და შენს მდებარეობას მოწყობილობაზე აჩვენებს. ბოტი ზუსტ კოორდინატებს OpenFreeMap-ს არ უგზავნის. ფეხით მარშრუტის ბმული გარე რუკას მხოლოდ დანიშნულების წერტილს გადასცემს. საწყის წერტილს რუკა ცალკე გთხოვს.

**კატალოგი.** ბოტი იმახსოვრებს არჩეულ ქალაქს შემდეგი ძიებისა და დამატებისთვის. მონახაზი ბოლო ნაბიჯიდან მაქსიმუმ 10 წუთით ინახება მეხსიერებაში. გამოქვეყნების დადასტურების შემდეგ ობიექტის მისამართი და მდებარეობა საჯარო ხდება. მიუთითეთ მხოლოდ ობიექტის საჯარო მისამართი და მდებარეობა. ბოტი მომხმარებლის კოორდინატებსა და მისამართებს Nominatim-ს არ უგზავნის. კატალოგის ცალკე იმპორტისას Nominatim ქალაქს საჯარო წერტილის მიხედვით ადგენს. რუკის ბმულზე დაჭერით იხსნება გარე სერვისი.

**სხვა მონაცემები.** კატალოგის, პროფილის, მოდერაციისა და სტატისტიკისთვის ბოტი ინახავს Telegram ID-ს, სახელსა და მომხმარებლის სახელს, ენას, სახელის ჩვენების პარამეტრებს, პირველი ვიზიტის წყაროს, შენახულ ობიექტებს, შეფასების ერთჯერად შეხსენებებს (გაგზავნამდე, გაუქმებამდე ან ობიექტის შეფასებამდე), შეფასებებს, მიმოხილვებს, ფოტოს იდენტიფიკატორებსა და საჩივრებს. შეგიძლიათ აირჩიოთ, გამოჩნდეს თუ არა თქვენი სახელი მიმოხილვებში, პირველაღმომჩენის ნიშნულზე და ქალაქის ავტორების სიაში. როდესაც სახელის ჩვენება ჩართულია, სახელთან ერთად ჩანს ბოტში მიღებული მიღწევების ნიშნები, ხოლო ავტორების სიაში — ამ ქალაქში თქვენი შეფასებების რაოდენობა. ბოტი ინახავს აქტივობის თარიღებსა და ცალკეული მოვლენების დროს. დღიური ლიმიტისთვის ბოტი ინახავს Telegram ID-სა და დროს ახალი შეფასების, კერძის ფასის ცვლილებისა და მიმოხილვაში ფოტოს დამატების ან შეცვლისას. წაშლილი შეფასება შეფასებიდან 24 საათის განმავლობაში ლიმიტში ითვლება. აქტივობის თარიღები, მოვლენები და საჩივრები 30 დღის შემდეგ იშლება. ბოტი მიღწევის შეტყობინების ჩანაწერს ანგარიშის წაშლამდე ინახავს, რათა შეტყობინება არ განმეორდეს. Telegram ID-ის შემცველი ტექნიკური ლოგები როტაციამდე ინახება, მაქსიმუმ სამი 5 მბ-იანი ფაილი. Telegram შეტყობინებებსა და დანართებს საკუთარი [პოლიტიკის](https://telegram.org/privacy) მიხედვით ამუშავებს.

**შენახვა.** მონაცემები Google Cloud-ის სერვერზე ინახება. სერვერის დისკი და მისი სნეპშოტები მოსვენების მდგომარეობაში დაშიფრულია. დისკის სნეპშოტები 7 დღემდე ინახება და შეიძლება ბაზიდან უკვე წაშლილ მონაცემებს შეიცავდეს. პროფილის მონაცემები და მასთან დაკავშირებული ჩანაწერები სამუშაო ბაზაში პროფილის წაშლამდე რჩება. ადმინისტრატორი საჩივრების მონაცემებს მოდერაციისთვის იყენებს.

**წაშლა.** ბარათზე ღილაკი «🗑 შეფასების წაშლა» შლის თქვენს შეფასებას მიმოხილვასა და ფოტოსთან ერთად. ბრძანება `/delete_me` პროფილსა და მასთან დაკავშირებულ ჩანაწერებს სამუშაო ბაზიდან შლის. გამოქვეყნებული ობიექტებისა და კერძების ბარათები კატალოგში პროფილთან კავშირის გარეშე რჩება. ტექნიკური ლოგები როტაციისას იშლება. ჩატის შეტყობინებების მართვა Telegram-ში შეგიძლიათ.

**მიმოხილვები და ფოტოები.** მიმოხილვის ან ფოტოს გაგზავნით ბოტს მის ბარათებზე ჩვენების არაექსკლუზიურ უფლებას აძლევთ, სანამ თქვენ ან მოდერატორი მას არ წაშლით. ბარათის, მიმოხილვის ან ფოტოს შესახებ მოდერატორს შეგიძლიათ შეატყობინოთ ღილაკით «🚩 გასაჩივრება».

**თქვენი უფლებები.** შეგიძლიათ მოითხოვოთ თქვენი მონაცემების ასლი, არაზუსტი მონაცემების გასწორება, დამუშავებაზე შეწინააღმდეგება ან თანხმობის გაუქმება პასუხისმგებელი პირისთვის მიწერით. პასუხს 30 კალენდარული დღის განმავლობაში მიიღებთ. თუ თვლით, რომ თქვენი უფლებები დაირღვა, შეგიძლიათ მიმართოთ თქვენი ქვეყნის პერსონალურ მონაცემთა დაცვის ორგანოს.
