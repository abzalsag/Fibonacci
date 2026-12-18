# Fibonacci · React + TypeScript + Tailwind CSS 4

Из папки frontend при запущенном Go API на порту 8089 выполните npm ci и npm run dev. Для сборки используйте npm run build. Проверено на Node 26. Для генерации типов из OpenAPI выполните npm run types. Vite проксирует /api/ на API_BASE_URL, по умолчанию http://127.0.0.1:8089. Для production настройте тот же прокси или укажите VITE_API_BASE_URL с префиксом /api/v1. Настройки в .env.example. JWT хранится в sessionStorage, при 401 сессия закрывается.

## Экраны и запросы
- Главная и каталог — GET /categories, /search с sort=title. Сортировка цен локальная на странице до 100 товаров из-за SQLSTATE 42703 при серверной сортировке. В гостевой подборке /discovery/trending приоритет отдан товарам с фотографиями. С авторизацией используется /recommendations, порядок задаёт сервис по категориям избранного. Процент на карточках — разница с исторической средней по /discovery/price-drops.
- Магазины — /stores, /stores/analytics, /store-subscriptions и /stores/{id}/subscribe. Фильтр store_id показывает ассортимент, минимальная цена карточки относится ко всем магазинам. При переходе открывается история выбранного продавца. Если logo_url пуст, используются локальные значки сайтов из public/stores, для Freedom Market — значок группы Freedom. Исходные данные о магазинах возвращает API.
- Товар и предложения — /products/{id}, /products/{id}/offers, /offers/{id}/history. Ссылки mock.fibonacci.local и example.com заменяются переходом в профиль продавца. Фото из API имеют приоритет над assets/products. Иллюстрации DummyJSON отмечены отдельно.
- Отзывы и вопросы — GET /products/{id}/reviews и /products/{id}/questions, POST /reviews и /questions.
- Сравнение — /products/compare?ids=... для 2–10 товаров. Выбор товаров хранится в интерфейсе.
- Вход, регистрация и профиль — /auth/login, /auth/register, /users/me. Избранное и уведомления — /favorites, /alerts и DELETE по идентификатору.
- OpenAPI не описывает часть зарегистрированных маршрутов, включая /recommendations. Форматы уточнены по Go-обработчикам и структурам репозиториев. API.ts содержит сетевой слой. Реестр обнаруженных маршрутов в ROUTES.md.
- Реализованы основные пользовательские сценарии из Figma. Остальные экраны, включая админку, доступны в дизайн-прототипе. Проверка с записью в аккаунт не проводилась.
