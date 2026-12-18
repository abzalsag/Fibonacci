import { useState, useEffect } from "react";
import { api, type DemoOrder } from "./api";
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
export function Checkout({ page, id }: { page: string; id: string }) {
  const [orders, set] = useState<DemoOrder[]>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false),
    [retry, reload] = useState(0);
  const [item, select] = useState<{
    title: string;
    price: number;
    offer: string;
  }>();
  const [key] = useState(() => crypto.randomUUID());
  useEffect(() => {
    let live = true;
    fail("");
    const fetchData = async () => {
      if (page === "checkout") {
        const [p, a] = await Promise.all([api.product(id), api.offers(id)]);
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
                <select className="mt-2 block w-full" name="city">
                  <option>Алматы</option>
                  <option>Астана</option>
                  <option>Шымкент</option>
                </select>
              </label>
              <button className="on" disabled={busy}>
                Перейти к оплате <ArrowRight />
              </button>
            </form>
            <section className="!m-0">
              <Item title={item.title} price={item.price} />
              <p>Самовывоз · бесплатно</p>
              <b>Итого {money(item.price)}</b>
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
          {pending ? (
            <div className="grid gap-2">
              <button
                className="on"
                disabled={busy}
                onClick={() =>
                  save(() => api.confirmOrder(order.id, "approve"))
                }
              >
                {busy
                  ? "Обработка…"
                  : "Оплатить " + money(order.amount) + " · демо"}
              </button>
              <button
                disabled={busy}
                onClick={() =>
                  save(() => api.confirmOrder(order.id, "decline"))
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
