import { useEffect, useState } from "react";
import {
  Gift,
  Store,
  Settings,
  UserPlus,
  LogOut,
  History,
  Info,
  ShoppingBag,
  ChevronRight,
  Heart,
  Bell,
  Copy,
  TicketPercent,
} from "lucide-react";
import { api, type Club, type Action, type Prefs } from "./api";
import { catalogPhotos } from "./catalogPhotos";
const fmt = (n: number) => n.toLocaleString("ru-RU");
const menu = [
  ["history", "История просмотров", History],
  ["settings", "Настройки", Settings],
  ["sell", "Продавайте на Pascal", Store],
  ["about", "О сервисе", Info],
] as const;
const sessionKey = "fibonacci.other";
export function addUser(email: string) {
  if (sessionStorage.jwt)
    sessionStorage.setItem(
      sessionKey,
      JSON.stringify({ email, token: sessionStorage.jwt }),
    );
  sessionStorage.removeItem("jwt");
  location.replace("#register");
  location.reload();
}
function swap(email: string) {
  const next = JSON.parse(sessionStorage.getItem(sessionKey) || "null");
  if (!next) return;
  sessionStorage.setItem(
    sessionKey,
    JSON.stringify({ email, token: sessionStorage.jwt }),
  );
  sessionStorage.jwt = next.token;
  location.reload();
}
export function Profile({
  name,
  email,
  tab,
}: {
  name: string;
  email: string;
  tab: string;
}) {
  const [club, set] = useState<Club>(),
    [prefs, settings] = useState<Prefs>(),
    [views, history] = useState<Awaited<ReturnType<typeof api.recent>>>(),
    [busy, lock] = useState(false),
    [msg, say] = useState(""),
    [amount, price] = useState(5000),
    [key, newKey] = useState(() => crypto.randomUUID());
  const other = JSON.parse(sessionStorage.getItem(sessionKey) || "null");
  useEffect(() => {
    let alive = true;
    api
      .club()
      .then((c) => alive && set(c))
      .catch((e) => alive && say(e.message));
    if (tab === "settings")
      api
        .prefs()
        .then((p) => alive && settings(p))
        .catch((e) => alive && say(e.message));
    if (tab === "history")
      api
        .recent()
        .then((v) => alive && history(v))
        .catch((e) => alive && say(e.message));
    return () => {
      alive = false;
    };
  }, [tab]);
  async function perform(job: () => Promise<void>, text: string) {
    if (busy) return;
    lock(true);
    say("");
    try {
      await job();
      say(text);
    } catch (e) {
      say(e instanceof Error ? e.message : "Ошибка. Повторите попытку");
    } finally {
      lock(false);
    }
  }
  const action = (a: Action, text: string) =>
    perform(async () => {
      set(await api.club(a));
      if (a.action === "buy") newKey(crypto.randomUUID());
    }, text);
  return (
    <div className="member">
      <div className="identity">
        <strong>{(name || email).charAt(0).toUpperCase()}</strong>
        <div>
          <h1>{name || "Мой профиль"}</h1>
          <div>{email}</div>
        </div>
      </div>
      <div className="memberGrid">
        <div className="memberMenu">
          <a href="#profile" className={!tab ? "selected" : ""}>
            <TicketPercent />
            Мои привилегии
          </a>
          <a href="#orders">
            <ShoppingBag />
            Мои демопокупки
          </a>
          <a href="#favorites">
            <Heart />
            Избранное
          </a>
          <a href="#alerts">
            <Bell />
            Уведомления
          </a>
          {menu.map(([k, t, Icon]) => (
            <a
              key={k}
              href={"#profile/" + k}
              className={tab === k ? "selected" : ""}
            >
              <Icon />
              {t}
            </a>
          ))}
          {other && other.email !== email && (
            <button onClick={() => swap(email)}>
              <UserPlus />
              Переключиться на {other.email}
            </button>
          )}
          <button onClick={() => addUser(email)}>
            <UserPlus />
            Добавить пользователя
          </button>
          <button
            className="logout"
            onClick={() => {
              sessionStorage.removeItem("jwt");
              sessionStorage.removeItem(sessionKey);
              location.replace("#");
              location.reload();
            }}
          >
            <LogOut />
            Выйти
          </button>
        </div>
        <div className="memberBody">
          {tab && (
            <a className="backClub" href="#profile">
              ← Мой профиль
            </a>
          )}
          {msg && (
            <p role="status" className="clubNotice">
              {msg}
            </p>
          )}
          {tab === "history" ? (
            <>
              <h2>История просмотров</h2>
              {views?.length === 0 && (
                <p>Откройте товар, чтобы он появился здесь.</p>
              )}
              {views?.map((x) => (
                <a
                  className="seen"
                  key={x.product_id}
                  href={"#product/" + x.product_id}
                >
                  <img
                    src={catalogPhotos[x.title.toLowerCase()] || x.image_url}
                    alt=""
                  />
                  <div>
                    {x.title}
                    <small>
                      от {fmt(x.lowest_price)} ₸ · Просмотров: {x.view_count}
                    </small>
                  </div>
                  <ChevronRight />
                </a>
              ))}
            </>
          ) : tab === "settings" ? (
            <>
              <h2>Настройки</h2>
              {prefs && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    perform(async () => {
                      settings(await api.prefs(prefs));
                    }, "Настройки сохранены");
                  }}
                >
                  {(
                    [
                      ["email_notifications", "Уведомления по почте"],
                      ["price_alert_notifications", "Снижение цены"],
                      ["product_recommendations", "Персональные рекомендации"],
                    ] as const
                  ).map(([k, t]) => (
                    <label key={k}>
                      {t}
                      <input
                        type="checkbox"
                        checked={prefs[k]}
                        onChange={(e) =>
                          settings({ ...prefs, [k]: e.target.checked })
                        }
                      />
                    </label>
                  ))}
                  <button className="on" disabled={busy}>
                    Сохранить
                  </button>
                </form>
              )}
            </>
          ) : tab === "about" ? (
            <>
              <h2>О сервисе</h2>
              <p>
                Fibonacci помогает сравнивать цены магазинов Казахстана в тенге.
                Сохраняйте товары и следите за изменением цены в карточке.
              </p>
              <p>
                Цены учебные. В Pascal можно проверить оформление заказа, скидки
                и подарочные сертификаты без реальных платежей.
              </p>
              <a href="#stores">Все магазины</a>
            </>
          ) : !club ? (
            !msg && <p>Загрузка…</p>
          ) : tab === "sell" ? (
            <>
              <h2>Продавайте на Pascal</h2>
              <p>
                Оставьте учебную заявку на открытие магазина. Она сохранится в
                вашем профиле без публикации товаров.
              </p>
              {club.seller ? (
                <b>Заявка принята · {club.seller}</b>
              ) : (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    action(
                      {
                        action: "seller",
                        name: String(
                          new FormData(e.currentTarget).get("shop"),
                        ).trim(),
                      },
                      "Заявка сохранена",
                    );
                  }}
                >
                  <input
                    name="shop"
                    placeholder="Название магазина"
                    required
                    minLength={2}
                    maxLength={100}
                  />
                  <button disabled={busy} className="on">
                    Отправить заявку
                  </button>
                </form>
              )}
            </>
          ) : (
            <>
              <div className="supercard">
                <div className="clubArt" aria-hidden="true">
                  <img src="/supercard.webp" alt="" />
                </div>
                <small>
                  <img src="/stores/pascal.svg" alt="" width="29" height="29" />{" "}
                  Pascal Club
                </small>
                <h2>Суперкарта</h2>
                <p>Скидка 3% на товары Pascal</p>
                <button
                  disabled={busy || club.card}
                  onClick={() =>
                    action(
                      { action: "activate" },
                      "Скидка применится при оформлении заказа",
                    )
                  }
                >
                  {club.card ? "✓ Карта активна" : "Получить бесплатно"}
                </button>
              </div>
              <div className="credit">
                <strong>{fmt(club.points)} Б</strong>
                <div>
                  <b>Кэшбэк 2% в Pascal</b>
                  <small>
                    1 балл = 1 ₸. Баллами можно покрыть до половины суммы после
                    скидки.
                  </small>
                </div>
              </div>
              <div className="giftHead">
                <Gift />
                <h2>Дарите сертификаты</h2>
              </div>
              <p>
                Выберите номинал и передайте код получателю. Покупка учебная,
                без списания денег.
              </p>
              <div className="giftRow">
                {[5000, 10000, 25000].map((n) => (
                  <button
                    key={n}
                    aria-pressed={amount === n}
                    onClick={() => price(n)}
                  >
                    {fmt(n)} ₸
                  </button>
                ))}
              </div>
              <button
                className="on"
                disabled={busy}
                onClick={() =>
                  action(
                    { action: "buy", amount, key },
                    "Сертификат готов. Скопируйте код и передайте его получателю.",
                  )
                }
              >
                Купить сертификат · демо
              </button>
              {club.gifts.map((g) => (
                <div className="giftCode" key={g.code}>
                  <div>
                    <b>{fmt(g.amount)} ₸</b>
                    <small>{g.used ? "Использован" : g.code}</small>
                  </div>
                  {!g.used && (
                    <button
                      onClick={() =>
                        perform(
                          () => navigator.clipboard.writeText(g.code),
                          "Код скопирован",
                        )
                      }
                    >
                      <Copy />
                      Подарить
                    </button>
                  )}
                </div>
              ))}
              <form
                className="redeem"
                onSubmit={(e) => {
                  e.preventDefault();
                  action(
                    {
                      action: "redeem",
                      code: String(
                        new FormData(e.currentTarget).get("code"),
                      ).trim(),
                    },
                    "Баллы зачислены",
                  );
                }}
              >
                <input
                  name="code"
                  required
                  placeholder="Код сертификата"
                  aria-label="Код сертификата"
                />
                <button disabled={busy}>Активировать</button>
              </form>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
