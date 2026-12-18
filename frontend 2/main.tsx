import { Checkout } from "./Checkout";
import { catalogPhotos } from "./catalogPhotos";
import "./tail.css";
import { useState, useEffect, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowRight,
  ArrowUpRight,
  Heart,
  Search,
  Bell,
  User,
  ChartNoAxesColumn,
  LayoutGrid,
  ChevronLeft,
  Package,
  Headphones,
  Watch,
  Smartphone,
  Laptop,
  Footprints,
  Shirt,
  Gamepad2,
  Camera,
  Speaker,
  Guitar,
  Tv,
  Refrigerator,
  Microwave,
  Dumbbell,
  House,
  Tag,
  Store,
  Trash2,
} from "lucide-react";
import { api, type Shop, type Product, type Offer, type Point } from "./api";
import "./style.css";
const money = (v: number) =>
  v.toLocaleString("ru-RU", { maximumFractionDigits: 2 }) + " ₸";
const go = (s: string) => (location.hash = s);
const message = (e: unknown) =>
  e instanceof Error && e.message !== "Failed to fetch"
    ? e.message
    : "Проверьте подключение к API";
function useData<T>(load: () => Promise<T>, key: string) {
  const [tag, mark] = useState(key),
    [data, set] = useState<T>(),
    [err, error] = useState(""),
    [rev, bump] = useState(0);
  useEffect(() => {
    let active = true;
    mark(key);
    set(undefined);
    error("");
    load()
      .then((v) => {
        if (active) set(v);
      })
      .catch((e) => {
        if (active) error(message(e));
      });
    return () => {
      active = false;
    };
  }, [key, rev]);
  return {
    data: key === tag ? data : undefined,
    view: (render: (v: T) => ReactNode) =>
      key !== tag ? (
        <section className="load">Загрузка…</section>
      ) : err ? (
        <section role="alert">
          {err} <button onClick={() => bump(rev + 1)}>Повторить</button>
        </section>
      ) : data === undefined ? (
        <section className="load">Загрузка…</section>
      ) : (
        render(data)
      ),
  };
}
function Logo({ shop }: { shop?: Shop }) {
  const [fallback, set] = useState(0);
  const local =
    shop && /^[a-z0-9-]+$/.test(shop.slug)
      ? "/stores/" + shop.slug + ".png"
      : "";
  const sources = [shop?.logo_url, local].filter(Boolean) as string[];
  return sources[fallback] ? (
    <img
      className="size-9 shrink-0 rounded-xl bg-white object-contain p-0.5"
      alt=""
      src={sources[fallback]}
      onError={() => set((n) => n + 1)}
    />
  ) : (
    <Store />
  );
}
function categoryIcon(t: string) {
  const Icon = /телефон|смартфон/i.test(t)
    ? Smartphone
    : /компьют|ноут/i.test(t)
      ? Laptop
      : /обувь/i.test(t)
        ? Footprints
        : /одежд/i.test(t)
          ? Shirt
          : /электрон|аудио/i.test(t)
            ? Headphones
            : /спорт/i.test(t)
              ? Dumbbell
              : /быт/i.test(t)
                ? Refrigerator
                : Tag;
  return <Icon />;
}
function localPhoto(p: Pick<Product, "title">) {
  return catalogPhotos[p.title.trim().toLowerCase()] ?? "";
}
function Photo({ p }: { p: Pick<Product, "title" | "image_url"> }) {
  const [failed, setFailed] = useState<string[]>([]);
  const url = [p.image_url, localPhoto(p)].find(
    (v) => v && !failed.includes(v),
  );
  return (
    <div className="photo">
      {url ? (
        <img
          loading="lazy"
          src={url}
          alt={p.title}
          onError={() => setFailed((a) => [...a, url])}
        />
      ) : (
        <Package className="text-indigo-300" />
      )}
    </div>
  );
}
function History({ offer, shop }: { offer: Offer; shop?: Shop }) {
  const h = useData(() => api.history(offer.id), offer.id);
  return (
    <section>
      <h3 className="flex items-center gap-2">
        <Logo shop={shop} />
        История цены · {offer.store_name}
      </h3>
      {h.view((a) => {
        const rows = [...a].sort(
          (a, b) => Date.parse(a.recorded_at) - Date.parse(b.recorded_at),
        );
        if (!rows.length) return "Нет данных за период";
        const vals = rows.map((v) => v.price),
          low = Math.min(...vals),
          high = Math.max(...vals);
        const date = (r: Point) =>
          r.recorded_at.slice(0, 10).split("-").reverse().join(".");
        return (
          <>
            {rows.length > 1 ? (
              <svg viewBox="0 0 320 120" style={{ width: "100%", height: 140 }}>
                <polyline
                  fill="none"
                  stroke="#373acb"
                  strokeWidth="3"
                  points={rows
                    .map((v, i) =>
                      [
                        6 + (i * 308) / (rows.length - 1),
                        108 - (96 * (v.price - low)) / (high - low || 1),
                      ].join(","),
                    )
                    .join(" ")}
                />
              </svg>
            ) : (
              <p>Пока доступен один замер</p>
            )}
            <div className="line">
              <span>{date(rows[0])}</span>
              <b>
                {money(low)} {high !== low ? " – " + money(high) : ""}
              </b>
            </div>
          </>
        );
      })}
    </section>
  );
}
const Empty = ({ text }: { text: string }) => (
  <section>
    <h3>{text}</h3>
    <button onClick={() => go("catalog")}>В каталог</button>
  </section>
);
function App() {
  const [mobile, setMobile] = useState(innerWidth <= 900);
  useEffect(() => {
    const resize = () => setMobile(innerWidth <= 900);
    window.addEventListener("resize", resize);
    return () => window.removeEventListener("resize", resize);
  }, []);
  const [hash, route] = useState(location.hash.slice(1)),
    [auth, session] = useState(!!sessionStorage.jwt),
    [version, bump] = useState(0),
    [notice, say] = useState(""),
    [busy, wait] = useState(false),
    [cmp, compare] = useState<string[]>([]),
    [sort, order] = useState("title"),
    [choice, choose] = useState(""),
    [previous, remember] = useState("profile");
  const [page = "", id = "", cat = "", offset = "0"] = hash.split("/"),
    q = decodeURIComponent(id),
    home = !page,
    browse = home || page === "catalog" || page === "store";
  const shops = useData(api.shops, "stores");
  const shopById = (key: string) => shops.data?.find((v) => v.id === key);
  const stats = useData(
    () =>
      page === "stores" || page === "store" ? api.stats() : Promise.resolve([]),
    page,
  );
  const suggestions = useData(
    () => (home ? api.suggestions(auth) : Promise.resolve([])),
    String(home) + auth + version,
  );
  const drops = useData(api.drops, "drops");
  const subs = useData(
    () => (auth ? api.subscriptions() : Promise.resolve([])),
    auth + "-" + version,
  );
  const subscribed = subs.data?.some((s) => s.store_id === id) ?? false;
  const feedback = useData(
    () => (page === "reviews" ? api.reviews(id) : Promise.resolve([])),
    hash + version,
  );
  const qa = useData(
    () => (page === "questions" ? api.questions(id) : Promise.resolve([])),
    hash + version,
  );

  const pascal = shops.data?.find((s) => s.slug === "pascal");
  const shop = page === "store" ? shopById(id) : undefined;
  const storeLink = (s: Shop) => (
    <a
      key={s.id}
      href={"#store/" + s.id}
      className="flex min-w-fit items-center gap-2 rounded-2xl border border-slate-100 bg-white px-3 py-2 text-sm"
    >
      <Logo shop={s} />
      {s.name}
    </a>
  );

  useEffect(() => {
    const change = () => {
      route(location.hash.slice(1));
      window.scrollTo(0, 0);
      choose("");
    };
    const expired = () => {
      session(false);
      remember(location.hash.slice(1));
      go("login");
    };
    window.addEventListener("hashchange", change);
    window.addEventListener("expired", expired);
    return () => {
      removeEventListener("hashchange", change);
      removeEventListener("expired", expired);
    };
  }, []);
  useEffect(() => {
    if (notice) {
      let timer = setTimeout(() => say(""), 3800);
      return () => clearTimeout(timer);
    }
  }, [notice]);
  const categories = useData(api.categories, "cats"),
    hits = useData(
      () =>
        browse
          ? api.search(
              page === "store" ? "" : q,
              cat,
              +offset,
              page === "store" ? id : "",
            )
          : Promise.resolve([]),
      hash,
    );
  const detail = useData(
    () =>
      page === "product"
        ? Promise.all([api.product(id), api.offers(id)])
        : Promise.resolve(null),
    hash,
  );
  const favorite = useData(
    () => (auth ? api.favorites() : Promise.resolve([])),
    auth + "-" + version,
  );
  const alerts = useData(
    () => (auth && page === "alerts" ? api.alerts() : Promise.resolve([])),
    hash + auth + version,
  );
  const user = useData(
    () => (auth && page === "profile" ? api.me() : Promise.resolve(null)),
    hash + auth,
  );
  const comparison = useData(
    () =>
      page === "compare" && cmp.length >= 2
        ? api.compare(cmp)
        : Promise.resolve([]),
    page + cmp.join(),
  );
  function protect(fn: () => void) {
    if (auth) fn();
    else {
      remember(hash || "home");
      go("login");
    }
  }
  async function run(fn: () => Promise<void>) {
    if (busy) return;
    wait(true);
    try {
      await fn();
      bump((n) => n + 1);
    } catch (e) {
      say(message(e));
    } finally {
      wait(false);
    }
  }
  function fav(key: string) {
    const has = favorite.data?.some((v) => v.product_id === key);
    return (
      <button
        aria-label="Избранное"
        disabled={busy || (auth && !favorite.data)}
        onClick={() =>
          protect(() =>
            run(async () => {
              await api.favorite(key, !!has);
              say(has ? "Убрано из избранного" : "Добавлено в избранное");
            }),
          )
        }
      >
        <Heart fill={has ? "#ed4865" : "none"} />
      </button>
    );
  }
  function toggle(key: string) {
    const yes = cmp.includes(key);
    return (
      <button
        className={yes ? "on" : ""}
        aria-label="Сравнить"
        onClick={() =>
          yes
            ? compare(cmp.filter((i) => i !== key))
            : cmp.length < 10
              ? compare([...cmp, key])
              : say("Можно сравнить до 10 товаров")
        }
      >
        <ChartNoAxesColumn />
      </button>
    );
  }
  const search = (
    <form
      className="search"
      key={hash}
      onSubmit={(e) => {
        e.preventDefault();
        go(
          "catalog/" +
            encodeURIComponent(
              String(new FormData(e.currentTarget).get("q")).trim(),
            ),
        );
      }}
    >
      <Search />
      <input
        name="q"
        defaultValue={page === "catalog" ? q : ""}
        placeholder="Найти товар или бренд"
      />
      <button aria-label="Найти" className="on">
        <ArrowRight />
      </button>
    </form>
  );
  function Discount({ id }: { id: string }) {
    const item = drops.data?.find((d) => d.product_id === id);
    return item && item.drop_percent >= 1 ? (
      <span
        title={
          "Относительно средней исторической цены " + money(item.average_price)
        }
        className="absolute left-2 top-2 rounded-lg bg-emerald-100 px-2 py-1 text-xs font-bold text-emerald-800"
      >
        −{Math.round(item.drop_percent)}%
      </span>
    ) : null;
  }
  const register = page === "register";
  return (
    <>
      <header>
        <a href="#" className="logo">
          <img width="36" height="36" src="/fibonacci.svg" alt="" />
          Fibonacci
        </a>
        <small>Демо</small>
        <a
          className="ml-auto flex bg-white text-sm text-indigo-700"
          href="#stores"
        >
          <Store />
          Магазины
        </a>
        <nav>
          {[
            ["catalog", "Каталог", <LayoutGrid />],
            [
              "compare",
              "Сравнить " + (cmp.length || ""),
              <ChartNoAxesColumn />,
            ],
            ["favorites", "Избранное", <Heart />],
            ["alerts", "Цены", <Bell />],
            ["profile", "Профиль", <User />],
          ].map(([path, title, icon]) => (
            <a
              className={page === path ? "active" : ""}
              href={"#" + path}
              key={String(path)}
            >
              {icon}
              {title}
            </a>
          ))}
        </nav>
      </header>
      <main>
        {!home && (
          <button
            className="back"
            onClick={() => (history.state?.fib ? history.back() : go(""))}
          >
            <ChevronLeft />
            Назад
          </button>
        )}
        {page === "pascal" ? (
          shops.view((all) => (
            <>
              <h1>Pascal</h1>
              <p>Учебный магазин · демо-оплата без списаний</p>
              {all.filter((s) => s.slug === "pascal").map(storeLink)}
              <a href="#orders">Мои демопокупки</a>
            </>
          ))
        ) : auth && ["checkout", "receipt", "orders"].includes(page) ? (
          <Checkout key={hash} page={page} id={id} />
        ) : page === "reviews" || page === "questions" ? (
          <>
            <h1>{page === "reviews" ? "Отзывы" : "Вопросы и ответы"}</h1>
            <a href={"#product/" + id}>Перейти к товару</a>
            <section>
              <form
                className="flex flex-col gap-3"
                onSubmit={(e) => {
                  e.preventDefault();
                  const form = e.currentTarget;
                  const f = new FormData(form),
                    body = String(f.get("body")).trim();
                  if (!body) return say("Введите текст");
                  protect(() =>
                    run(async () => {
                      if (page === "reviews")
                        await api.review(id, Number(f.get("rating")), body);
                      else await api.question(id, body);
                      form.reset();
                      say("Отправлено");
                    }),
                  );
                }}
              >
                {page === "reviews" && (
                  <select name="rating" aria-label="Оценка">
                    {[5, 4, 3, 2, 1].map((n) => (
                      <option key={n} value={n}>
                        {n} ★
                      </option>
                    ))}
                  </select>
                )}
                <textarea
                  className="rounded-xl bg-white p-4"
                  name="body"
                  required
                  placeholder={
                    page === "reviews"
                      ? "Расскажите о товаре"
                      : "Задайте вопрос"
                  }
                ></textarea>
                <button disabled={busy} className="on">
                  {auth ? "Отправить" : "Войти для публикации"}
                </button>
              </form>
            </section>
            {page === "reviews"
              ? feedback.view((rows) =>
                  rows.length ? (
                    rows.map((r) => (
                      <section key={r.id}>
                        <strong>
                          {r.full_name} · {r.rating} ★
                        </strong>
                        <p>{r.comment}</p>
                      </section>
                    ))
                  ) : (
                    <p>Отзывов пока нет</p>
                  ),
                )
              : qa.view((rows) =>
                  rows.length ? (
                    rows.map((r) => (
                      <section key={r.id}>
                        <strong>{r.question}</strong>
                        <p>{r.full_name}</p>
                        {r.answers?.map((a) => (
                          <p key={a.id}>
                            {a.full_name} · {a.answer}
                          </p>
                        ))}
                      </section>
                    ))
                  ) : (
                    <p>Вопросов пока нет</p>
                  ),
                )}
          </>
        ) : page === "stores" ? (
          <>
            <h1>Магазины</h1>
            {auth &&
              subs.view((list) =>
                list.length ? (
                  <>
                    <h2>Мои подписки</h2>
                    <div className="rail">
                      {shops.data
                        ?.filter((v) => list.some((x) => x.store_id === v.id))
                        .map(storeLink)}
                    </div>
                  </>
                ) : null,
              )}
            <p>Выберите магазин, чтобы посмотреть его ассортимент.</p>
            {shops.view((all) => (
              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {all
                  .filter((s) => s.is_active)
                  .map((s) => {
                    const stat = stats.data?.find((v) => v.store_id === s.id);
                    return (
                      <a
                        key={s.id}
                        href={"#store/" + s.id}
                        className="!justify-start border border-slate-100 !bg-white p-5 shadow-sm hover:shadow-md"
                      >
                        <Logo shop={s} />
                        <div className="min-w-0 flex-1">
                          <strong className="block">{s.name}</strong>
                          <small>
                            {stat
                              ? stat.product_count +
                                " товаров · " +
                                stat.cheapest_wins +
                                " лучших цен"
                              : "К товарам"}
                          </small>
                        </div>
                        <ArrowRight />
                      </a>
                    );
                  })}
              </div>
            ))}
          </>
        ) : browse ? (
          <>
            {home ? (
              <div className="hero winter">
                <small>✦　FIBONACCI　 /　 НОВЫЙ ГОД</small>
                <h1>Новогодние<br /><em>скидки</em></h1>
                <p>Сравнивайте цены на подарки в демокаталоге</p>
                <img className="winter-art" src="/gifts.webp" alt="" fetchPriority="high" />
                {search}
              </div>
            ) : (
              <section>{search}</section>
            )}
            {home && pascal && (
              <a
                href={"#store/" + pascal.id}
                className="my-4 flex !justify-start !bg-[#112940] px-4 py-3 !text-white"
              >
                <img src="/stores/pascal.svg" alt="" className="size-9" />
                <span className="flex-1">Pascal · Демо-покупка</span>
                <ArrowRight />
              </a>
            )}
            {page === "store" ? (
              <div className="my-6 flex flex-wrap items-center gap-4">
                <Logo shop={shop} />
                <h2 className="!m-0">{shop?.name || "Магазин"}</h2>
                {shop?.slug === "pascal" && (
                  <a href="#orders">Мои демопокупки</a>
                )}
                {shop && (
                  <button
                    className="on"
                    disabled={busy || (auth && !subs.data)}
                    onClick={() =>
                      protect(() =>
                        run(async () => {
                          await api.subscribe(shop.id, subscribed);
                          say(
                            subscribed
                              ? "Подписка отменена"
                              : "Подписка оформлена",
                          );
                        }),
                      )
                    }
                  >
                    {subscribed ? "Отписаться" : "Подписаться"}
                  </button>
                )}
                {shop?.website_url && /^https:\/\//.test(shop.website_url) && (
                  <a
                    href={shop.website_url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    Сайт <ArrowUpRight />
                  </a>
                )}
              </div>
            ) : (
              <>
                <div className="line">
                  <h2>Категории</h2>
                  <a
                    href="#catalog"
                    className="!bg-white text-sm text-indigo-700"
                  >
                    Каталог
                  </a>
                </div>
                {categories.view((c) => (
                  <div className="rail">
                    <a href="#catalog" className={!cat ? "on" : ""}>
                      Все
                    </a>
                    {[...c]
                      .sort(
                        (a, b) =>
                          Number(/смартфон|телефон|электрон/i.test(b.name)) -
                          Number(/смартфон|телефон|электрон/i.test(a.name)),
                      )
                      .map((x) => (
                        <a
                          key={x.id}
                          className={cat === x.id ? "on" : ""}
                          href={"#catalog//" + x.id}
                        >
                          {categoryIcon(x.name)}
                          {x.name}
                        </a>
                      ))}
                  </div>
                ))}
              </>
            )}
            {home && (
              <>
                <div className="line">
                  <h2>{auth ? "Для вас" : "Популярное"}</h2>
                  <a
                    className="!bg-white text-sm text-indigo-700"
                    href="#catalog"
                  >
                    Все товары
                  </a>
                </div>
                {suggestions.view((items) =>
                  items.length ? (
                    <div className="suggestions">
                      {(auth ? items : items.slice(0, 10)).map((v) => (
                        <article key={v.id}>
                          <a href={"#product/" + v.id}>
                            <Photo p={v} />
                            <Discount id={v.id} />
                            <small>{v.offer_count} предл.</small>
                            <strong>{v.title}</strong>
                            <b>
                              {v.offer_count
                                ? "от " + money(v.price)
                                : "Нет предложений"}
                            </b>
                          </a>
                          <div className="tools">
                            {fav(v.id)}
                            {toggle(v.id)}
                          </div>
                        </article>
                      ))}
                    </div>
                  ) : (
                    <p>Добавьте товары в избранное для подбора рекомендаций.</p>
                  ),
                )}
                <div className="line">
                  <h2>Магазины</h2>
                  <a
                    className="!bg-white text-sm text-indigo-700"
                    href="#stores"
                  >
                    Все магазины
                  </a>
                </div>
                {shops.view((all) => (
                  <div className="rail">
                    {all.filter((s) => s.is_active).map(storeLink)}
                  </div>
                ))}
              </>
            )}
            <div className="line">
              <h2>
                {page === "store"
                  ? "Ассортимент"
                  : home
                    ? "Витрина"
                    : q
                      ? "Поиск «" + q + "»"
                      : "Каталог"}
              </h2>
              <select
                aria-label="Сортировка"
                value={sort}
                onChange={(e) => order(e.target.value)}
              >
                <option value="title">По названию</option>
                <option value="asc">Дешевле</option>
                <option value="desc">Дороже</option>
              </select>
            </div>
            {hits.view((a) =>
              !a.length ? (
                <Empty text="Товары не найдены" />
              ) : (
                <>
                  <div className="catalog-grid">
                    {[...a]
                      .sort((x, y) =>
                        sort === "title"
                          ? 0
                          : (sort === "asc" ? 1 : -1) *
                            (x.lowest_price - y.lowest_price),
                      )
                      .map((x) => (
                        <article key={x.id}>
                          <a
                            href={
                              shop?.slug === "pascal"
                                ? "#checkout/" + x.id
                                : "#product/" +
                                  x.id +
                                  (shop ? "/" + shop.id : "")
                            }
                          >
                            <Photo p={x} />
                            {shop?.slug !== "pascal" && (
                              <Discount id={x.id} />
                            )}
                            <small>
                              {shop?.slug === "pascal"
                                ? "Pascal · самовывоз"
                                : (shop ? "Все магазины · " : "") +
                                  x.offer_count +
                                  " предл."}
                            </small>
                            <strong>{x.title}</strong>
                            <b>
                              {shop?.slug === "pascal"
                                ? "К покупке →"
                                : x.offer_count
                                  ? "от " + money(x.lowest_price)
                                  : "Нет предложений"}
                            </b>
                          </a>
                          <div className="tools">
                            {fav(x.id)}
                            {toggle(x.id)}
                          </div>
                        </article>
                      ))}
                  </div>
                  {a.length === 100 && (
                    <button
                      onClick={() =>
                        go("catalog/" + id + "/" + cat + "/" + (+offset + 100))
                      }
                    >
                      Следующие 100
                    </button>
                  )}
                </>
              ),
            )}
          </>
        ) : page === "product" ? (
          detail.view((d) => {
            if (!d) return null;
            const [x, offers] = d,
              o =
                offers.find((v) => v.id === choice) ||
                offers.find((v) => v.store_id === cat) ||
                offers[0];
            return (
              <>
                <div className="split">
                  <Photo p={x} />
                  <div>
                    <small>{x.brand}</small>
                    <h1>{x.title}</h1>
                    <p>{x.description}</p>
                    <div className="rail">
                      <a href={"#reviews/" + id}>Отзывы</a>
                      <a href={"#questions/" + id}>Вопросы</a>
                      {x.category_id && (
                        <a href={"#catalog//" + x.category_id}>Похожие</a>
                      )}
                    </div>
                    <h2>
                      {o ? "от " + money(offers[0].price) : "Нет предложений"}
                    </h2>
                    <div className="rail">
                      {fav(id)}
                      {toggle(id)}
                      <button
                        className="on"
                        onClick={() =>
                          protect(() => {
                            (
                              document.querySelector(
                                "dialog",
                              ) as HTMLDialogElement
                            ).showModal();
                          })
                        }
                      >
                        <Bell />
                        Следить за ценой
                      </button>
                    </div>
                  </div>
                </div>
                <dialog>
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      const amount = Number(
                        new FormData(e.currentTarget).get("price"),
                      );
                      run(async () => {
                        await api.alert(id, amount);
                        say("Уведомление создано");
                        go("alerts");
                      });
                    }}
                  >
                    <h2>Целевая цена, ₸</h2>
                    <input
                      required
                      name="price"
                      min=".01"
                      step=".01"
                      type="number"
                      placeholder="Введите сумму"
                    />
                    <button disabled={busy} className="on">
                      Создать уведомление
                    </button>
                    <button
                      type="button"
                      onClick={() => document.querySelector("dialog")?.close()}
                    >
                      Отмена
                    </button>
                  </form>
                </dialog>
                <div className="split">
                  <div>
                    <h2>Цены магазинов</h2>
                    <p>
                      {offers.length} предл. · Разница до{" "}
                      {money(
                        (offers.at(-1)?.price || 0) - (offers[0]?.price || 0),
                      )}
                    </p>
                    {offers.map((v) => (
                      <div key={v.id}>
                        <div className="line offer">
                          <button
                            onClick={() => choose(v.id)}
                            className={o.id === v.id ? "active" : ""}
                            aria-pressed={o.id === v.id}
                          >
                            <Logo shop={shopById(v.store_id)} />
                            <span className="text-left">
                              {v.store_name}
                              <small className="block text-xs font-normal">
                                {v.availability === "in_stock"
                                  ? "В наличии"
                                  : v.availability === "out_of_stock"
                                    ? "Нет в наличии"
                                    : "Уточните наличие"}
                              </small>
                            </span>
                          </button>
                          <b>{money(v.price)}</b>
                          {v.product_url === "#checkout/" + id ? (
                            <a
                              className="on !bg-indigo-700 !text-white"
                              href={v.product_url}
                            >
                              Купить
                            </a>
                          ) : /^https?:\/\//i.test(v.product_url) &&
                            !/^https?:\/\/(?:example\.com|mock\.fibonacci\.local)/i.test(
                              v.product_url,
                            ) ? (
                            <a
                              href={v.product_url}
                              target="_blank"
                              rel="noopener noreferrer"
                              aria-label="В магазин"
                            >
                              <ArrowUpRight />
                            </a>
                          ) : (
                            <a
                              href={"#store/" + v.store_id}
                              aria-label={"Профиль " + v.store_name}
                            >
                              <ArrowRight />
                            </a>
                          )}
                        </div>
                        {mobile && o.id === v.id && (
                          <div className="inline-history">
                            <History offer={v} shop={shopById(v.store_id)} />
                          </div>
                        )}
                      </div>
                    ))}
                    <p>
                      Нажмите на магазин для просмотра истории. Стрелка
                      открывает профиль продавца или доступное предложение.
                    </p>
                  </div>
                  {!mobile && o && (
                    <div className="wide-history">
                      <History offer={o} shop={shopById(o.store_id)} />
                    </div>
                  )}
                </div>
              </>
            );
          })
        ) : page === "compare" ? (
          <>
            <h1>Сравнение</h1>
            {cmp.length < 2 ? (
              <Empty text="Выберите минимум два товара" />
            ) : (
              comparison.view((a) => (
                <div className="rail">
                  {a.map((x) => (
                    <section key={x.id}>
                      <h3>{x.title}</h3>
                      <p>Магазинов · {x.store_count}</p>
                      <b>от {money(x.lowest_price)}</b>
                      <p>до {money(x.highest_price)}</p>
                      <p>Средняя · {money(x.average_price)}</p>
                      <p className="flex items-center gap-2">
                        <Logo
                          shop={shops.data?.find(
                            (v) => v.name === x.cheapest_store,
                          )}
                        />
                        {x.cheapest_store}
                      </p>
                      {toggle(x.id)}
                      <a href={"#product/" + x.id}>Открыть</a>
                    </section>
                  ))}
                </div>
              ))
            )}
          </>
        ) : !auth || register || page === "login" ? (
          <section className="account">
            <h1>{register ? "Регистрация" : "Вход"}</h1>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                let f = new FormData(e.currentTarget),
                  body = {
                    email: String(f.get("email")),
                    password: String(f.get("password")),
                  };
                run(async () => {
                  await api.login(
                    register
                      ? { ...body, full_name: String(f.get("name")) }
                      : body,
                  );
                  session(true);
                  say("Вход выполнен");
                  go(
                    ["login", "register"].includes(page)
                      ? previous === "home"
                        ? ""
                        : previous
                      : page,
                  );
                });
              }}
            >
              {register && (
                <input required name="name" placeholder="Имя" maxLength={150} />
              )}
              <input required type="email" placeholder="Email" name="email" />
              <input
                required
                type="password"
                minLength={register ? 8 : 1}
                maxLength={72}
                placeholder="Пароль"
                name="password"
              />
              <button disabled={busy} className="on">
                {register ? "Создать аккаунт" : "Войти"}
              </button>
              <a
                onClick={() => {
                  if (!register && page !== "login") remember(hash);
                }}
                href={register ? "#login" : "#register"}
              >
                {register ? "Уже есть аккаунт" : "Регистрация"}
              </a>
            </form>
          </section>
        ) : page === "favorites" ? (
          <>
            <h1>Избранное</h1>
            {favorite.view((a) =>
              a.length ? (
                a.map((x) => (
                  <div className="line offer" key={x.product_id}>
                    <a href={"#product/" + x.product_id}>{x.title}</a>
                    {fav(x.product_id)}
                  </div>
                ))
              ) : (
                <Empty text="Нет сохранённых товаров" />
              ),
            )}
          </>
        ) : page === "alerts" ? (
          <>
            <h1>Мои уведомления</h1>
            {alerts.view((a) =>
              a.length ? (
                a.map((x) => (
                  <section key={x.id}>
                    <AlertName id={x.product_id} />
                    <div className="line">
                      <b>Цель {money(x.target_price)}</b>
                      {x.is_active ? "Активно" : "Отключено"}
                      <button
                        aria-label="Удалить"
                        onClick={() =>
                          confirm("Удалить уведомление?") &&
                          run(async () => {
                            await api.remove(x.id);
                            say("Удалено");
                          })
                        }
                      >
                        <Trash2 />
                      </button>
                    </div>
                  </section>
                ))
              ) : (
                <Empty text="Пока нет уведомлений" />
              ),
            )}
          </>
        ) : (
          user.view((a) => (
            <section className="account">
              <h1>{a?.user.full_name}</h1>
              <p>{a?.user.email}</p>
              <a className="on mb-4" href="#orders">
                Мои демопокупки
              </a>
              <button
                onClick={() => {
                  sessionStorage.removeItem("jwt");
                  session(false);
                  go("");
                }}
              >
                Выйти
              </button>
            </section>
          ))
        )}
      </main>
      {notice && <aside role="status">{notice}</aside>}
    </>
  );
}
function AlertName({ id }: { id: string }) {
  return useData(() => api.product(id), id).view((x) => (
    <a href={"#product/" + id}>{x.title}</a>
  ));
}
window.addEventListener("hashchange", () =>
  history.replaceState({ fib: true }, ""),
);
createRoot(document.getElementById("root")!).render(<App />);
