import { cities } from "./cities";
import { Plan, Schedule } from "./NewPlan";
import { useState, useEffect } from "react";
import { api, type DemoOrder, banks, type Bank } from "./api";
import {
  CheckCircle2,
  ShieldCheck,
  Clock3,
  CircleX,
  ArrowRight,
} from "lucide-react";
import { catalogPhotos } from "./catalogPhotos";

const money = (v: number) => v.toLocaleString("ru-RU") + " ₸";
const status = {
  pending: "Ожидает оплаты",
  paid: "Куплено",
  declined: "Платёж отклонён",
};
function Item({ title, price }: { title: string; price: number }) {
  return (
    <div className="flex items-center gap-4">
      <img
        alt=""
        className="size-24 object-contain mix-blend-multiply"
        src={catalogPhotos[title.toLowerCase()]}
      />
      <div>
        <strong>{title}</strong>
        <p>1 шт. · {money(price)}</p>
      </div>
    </div>
  );
}
export function Checkout({
  page,
  id,
  initial,
}: {
  page: string;
  id: string;
  initial: number;
}) {
  const [bank, setBank] = useState<Bank>("Kaspi");
  const [months, term] = useState(0);
  const [orders, set] = useState<DemoOrder[]>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false),
    [retry, reload] = useState(0);
  const [item, select] = useState<{
    title: string;
    price: number;
    offer: string;
  }>();
  const [promo, code] = useState(""),
    [spend, usePoints] = useState(false);
  const [club, membership] = useState<Awaited<ReturnType<typeof api.club>>>();
  const [deal, offer] =
    useState<Awaited<ReturnType<typeof api.deals>>[number]>();
  const match = !!deal?.code && promo.trim().toUpperCase() === deal.code;
  const percent = Math.max(club?.card ? 3 : 0, match ? deal?.percent || 0 : 0);
  const price = item?.price || 0,
    discount = Math.floor((price * percent) / 100),
    limit = Math.min(club?.points || 0, Math.floor((price - discount) / 2)),
    used = spend ? limit : 0,
    total = price - discount - used;
  const [key] = useState(() => crypto.randomUUID());
  useEffect(() => {
    let live = true;
    fail("");
    const fetchData = async () => {
      if (page === "checkout") {
        const [p, a, c, d] = await Promise.all([
          api.product(id),
          api.offers(id),
          api.club(),
          api.deals(),
        ]);
        if (live) {
          membership(c);
          const match = d.find((x) => x.product_id === id);
          offer(match);
          term(match?.terms?.includes(initial) ? initial : 0);
        }
        const o = a.find(
          (x) =>
            x.product_url === "#checkout/" + id &&
            x.availability === "in_stock",
        );
        if (!o) throw Error("Предложение недоступно");
        if (live) select({ title: p.title, price: o.price, offer: o.id });
      } else {
        const a = await api.orders();
        if (live) set(a);
      }
    };
    fetchData().catch((e) => {
      if (live) fail(e.message);
    });
    return () => {
      live = false;
    };
  }, [page, id, retry]);
  async function save(fn: () => Promise<DemoOrder>) {
    if (busy) return;
    wait(true);
    fail("");
    try {
      let order = await fn();
      set([order]);
      location.hash = "receipt/" + order.id;
    } catch (e) {
      fail(e instanceof Error ? e.message : "Нет соединения");
    } finally {
      wait(false);
    }
  }
  const order = orders?.find((x) => x.id === id);
  const pending = order?.state === "pending";
  return (
    <div className="checkout mx-auto max-w-4xl">
      <div className="my-6 flex flex-wrap items-center gap-3">
        <img src="/stores/pascal.svg" className="size-11" alt="" />
        <b>Pascal</b>
        <span className="rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-800">
          Демо · без списаний
        </span>
      </div>
      {error && (
        <section role="alert">
          {error}
          <button onClick={() => reload(retry + 1)}>Обновить</button>
        </section>
      )}
      {page === "orders" ? (
        <>
          <h1>Мои демопокупки</h1>
          {orders?.length === 0 && <p>Покупок пока нет</p>}
          {orders?.map((v) => (
            <a
              className="mb-3 flex flex-wrap !justify-between gap-4"
              key={v.id}
              href={"#receipt/" + v.id}
            >
              <div>
                {v.title}
                <br />
                <small>{new Date(v.created_at).toLocaleString("ru-RU")}</small>
              </div>
              <div>
                {money(v.amount)} · {status[v.state]}
              </div>
              <ArrowRight />
            </a>
          ))}
          <a href="#pascal">К товарам</a>
        </>
      ) : page === "checkout" && item ? (
        <>
          <h1>Получение заказа</h1>
          <div className="grid gap-6 md:grid-cols-2">
            <form
              className="grid gap-4"
              onSubmit={(e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                save(() =>
                  api.createOrder(
                    item.offer,
                    key,
                    String(f.get("recipient")),
                    String(f.get("city")),
                    promo.trim(),
                    spend,
                    months,
                  ),
                );
              }}
            >
              <label>
                Имя получателя · можно вымышленное
                <input
                  className="mt-2 block w-full !bg-slate-100"
                  required
                  minLength={2}
                  maxLength={50}
                  placeholder="Например, Алия"
                  name="recipient"
                />
              </label>
              <label>
                Город самовывоза
                <select
                  className="mt-2 block w-full"
                  name="city"
                  defaultValue={localStorage.fibCity || "Алматы"}
                  onChange={(e) => {
                    localStorage.fibCity = e.target.value;
                    window.dispatchEvent(new Event("fibcity"));
                  }}
                >
                  {cities.map((c) => (
                    <option key={c}>{c}</option>
                  ))}
                </select>
              </label>
              {deal?.code && (
                <label>
                  Промокод Pascal
                  <input
                    className="mt-2 block w-full !bg-slate-100"
                    placeholder="Введите промокод"
                    value={promo}
                    onChange={(e) => code(e.target.value)}
                  />
                  {match ? (
                    <small>Скидка {percent}% применена</small>
                  ) : (
                    <button type="button" onClick={() => code(deal.code!)}>
                      Применить {deal.code}
                    </button>
                  )}
                  {promo.trim() && !match && (
                    <small role="alert">Проверьте промокод</small>
                  )}
                </label>
              )}
              {limit > 0 && (
                <label>
                  <input
                    type="checkbox"
                    checked={spend}
                    onChange={(e) => usePoints(e.target.checked)}
                  />{" "}
                  Списать {money(limit)} баллами
                </label>
              )}
              <button
                className="on"
                disabled={busy || (!!promo.trim() && !match)}
              >
                Перейти к оплате <ArrowRight />
              </button>
            </form>
            <section className="!m-0">
              <Item title={item.title} price={item.price} />
              <p>Самовывоз · бесплатно</p>
              {discount > 0 && (
                <p>
                  {match ? "Промокод" : "Суперкарта"} · −{money(discount)}
                </p>
              )}
              {club?.card && deal?.code && (
                <small>Действует наибольшая скидка.</small>
              )}
              {used > 0 && <p>Баллы · −{money(used)}</p>}
              {deal && (
                <Plan
                  deal={deal}
                  total={total}
                  value={months}
                  onChange={term}
                />
              )}
              <b>Итого {money(total)}</b>
              <p className="dealLine">
                Кэшбэк 2% · +{Math.floor(total * 0.02)} Б
              </p>
            </section>
          </div>
        </>
      ) : order ? (
        <section className="mx-auto max-w-lg">
          {pending ? (
            <Clock3 />
          ) : order.state === "paid" ? (
            <CheckCircle2 className="!size-10 text-emerald-600" />
          ) : (
            <CircleX className="!size-10 text-red-600" />
          )}
          <h1>{pending ? "Подтвердите оплату" : status[order.state]}</h1>
          <Item title={order.title} price={order.amount} />
          {order.months > 0 && (
            <>
              <b>Рассрочка · демо</b>
              <Schedule total={order.amount} months={order.months} />
            </>
          )}
          {order.discount > 0 && <p>Скидка · {money(order.discount)}</p>}
          {order.spent > 0 && (
            <p>
              Оплата баллами · {order.spent} Б{" "}
              {order.state === "paid" ? "списано" : "не списано"}
            </p>
          )}
          {order.state === "paid" && order.cashback > 0 && (
            <p className="dealLine">Начислено +{order.cashback} Б</p>
          )}
          <p>
            {order.recipient} · Самовывоз, {order.city}
          </p>
          <small className="block break-all">Заказ № {order.id}</small>
          <p>Создан · {new Date(order.created_at).toLocaleString("ru-RU")}</p>
          {order.finished_at && (
            <p>
              {status[order.state]} ·{" "}
              {new Date(order.finished_at).toLocaleString("ru-RU")}
            </p>
          )}
          <p className="flex items-center gap-2">
            <ShieldCheck />
            Учебный платёж. Деньги не списываются.
          </p>
          {order.bank && (
            <p className="paidBank">
              <BankLogo bank={order.bank} />
              Способ оплаты · {order.bank} (демо)
            </p>
          )}
          {pending && (
            <section className="bankChoice">
              <h3>Способ оплаты · демо</h3>
              <div>
                {banks.map((b) => (
                  <button
                    disabled={busy}
                    key={b}
                    aria-pressed={b === bank}
                    onClick={() => setBank(b)}
                  >
                    <BankLogo bank={b} />
                    <span>{b}</span>
                  </button>
                ))}
              </div>
              <p>Бонусы Pascal за покупку · +{order.cashback} Б</p>
              <small>Симуляция без подключения к банку</small>
            </section>
          )}
          {pending ? (
            <div className="grid gap-2">
              <button
                className="on"
                disabled={busy}
                onClick={() =>
                  save(() => api.confirmOrder(order.id, "approve", bank))
                }
              >
                {busy
                  ? "Обработка…"
                  : order.months
                    ? "Подтвердить график · демо"
                    : "Оплатить " + money(order.amount) + " · демо"}
              </button>
              <button
                disabled={busy}
                onClick={() =>
                  save(() => api.confirmOrder(order.id, "decline", bank))
                }
              >
                Проверить отказ
              </button>
            </div>
          ) : (
            <a className="on" href="#orders">
              Мои демопокупки
            </a>
          )}
        </section>
      ) : (
        !error && <p>{orders ? "Заказ не найден" : "Загрузка…"}</p>
      )}
    </div>
  );
}

function BankLogo({ bank }: { bank: string }) {
  const src: Record<Bank, string> = {
    Kaspi: "/stores/kaspi.png",
    Halyk: "/banks/halyk.svg",
    "Freedom Bank": "/banks/freedom.svg",
    "Forte Bank": "/banks/forte.svg",
  };
  return banks.some((b) => b === bank) ? (
    <img className="bankLogo" src={src[bank as Bank]} alt="" />
  ) : null;
}
