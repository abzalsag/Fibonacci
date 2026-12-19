import type { components } from "./schema";
type Model = components["schemas"];
export type Product = {
  id: string;
  title: string;
  brand: string | null;
  category_id: string | null;
  image_url: string | null;
  model?: string | null;
  description?: string | null;
};
export type Offer = {
  id: string;
  store_id: string;
  store_name: string;
  price: number;
  currency: string;
  product_url: string;
  availability: string;
};
export type Hit = Product & { lowest_price: number; offer_count: number };
type List<T> = { items: T[] | null };
type Favorite = { product_id: string; title: string; image_url: string | null };
type Alert = {
  id: string;
  product_id: string;
  target_price: number;
  is_active: boolean;
};
export type Point = { recorded_at: string; price: number };
type Comparison = {
  id: string;
  title: string;
  lowest_price: number;
  highest_price: number;
  average_price: number;
  store_count: number;
  cheapest_store: string;
};
const base = (import.meta.env.VITE_API_BASE_URL || "/api/v1").replace(
  /\/$/,
  "",
);
async function request<T>(
  url: string,
  method = "GET",
  data?: unknown,
  auth = false,
): Promise<T> {
  const token = sessionStorage.getItem("jwt");
  const r = await fetch(base + url, {
    method,
    headers: {
      ...(auth && token ? { Authorization: "Bearer " + token } : {}),
      ...(data ? { "Content-Type": "application/json" } : {}),
    },
    body: data ? JSON.stringify(data) : undefined,
  });
  if (auth && r.status === 401) {
    sessionStorage.removeItem("jwt");
    window.dispatchEvent(new Event("expired"));
    throw Error("Войдите в аккаунт заново");
  }
  if (r.status === 422)
    throw Error(
      url.includes("club")
        ? "Сертификат не найден или уже использован"
        : "Баланс изменился. Создайте заказ заново.",
    );
  if (!r.ok)
    throw Error(
      r.status === 401
        ? "Проверьте почту и пароль"
        : r.status === 409
          ? "Такая запись уже есть"
          : r.status === 400
            ? "Проверьте введённые данные"
            : "Сервис недоступен · " + r.status,
    );
  return r.status === 204 ? (undefined as T) : r.json();
}
const list = async <T>(path: string, auth = false) =>
  (await request<List<T>>(path, "GET", undefined, auth)).items ?? [];
export type Shop = {
  id: string;
  name: string;
  slug: string;
  logo_url: string | null;
  website_url: string | null;
  is_active: boolean;
};
export type Suggestion = Pick<Product, "id" | "title" | "image_url"> & {
  offer_count: number;
  price: number;
};
export const banks = ["Kaspi", "Halyk", "Freedom Bank", "Forte Bank"] as const;
export type Bank = (typeof banks)[number];
export type DemoOrder = Model["DemoOrder"];
export type Deal = Model["PascalDeal"];
export type Club = Model["PascalClub"];
export type Action = Model["ClubAction"];
export type Prefs = {
  email_notifications: boolean;
  price_alert_notifications: boolean;
  product_recommendations: boolean;
};
export const api = {
  leo: (query: string, context: string, language: "kk" | "ru") =>
    request<Model["LeoResults"]>("/leo/search", "POST", {
      query,
      context,
      language,
    }),
  deals: () => request<Deal[]>("/pascal/deals"),
  club: (body?: Action) =>
    request<Club>("/pascal/club", body ? "POST" : "GET", body, true),
  viewed: (id: string) =>
    request("/activity/views/" + id, "POST", undefined, true),
  recent: () =>
    list<Model["Viewed"]>("/activity/recently-viewed?limit=50", true),
  prefs: (body?: Prefs) =>
    request<Prefs>("/users/me/preferences", body ? "PUT" : "GET", body, true),

  orders: () => list<DemoOrder>("/demo-orders", true),
  createOrder: (
    offer_id: string,
    request_id: string,
    recipient: string,
    city: string,
    promo: string,
    spend: boolean,
    months: number,
  ) =>
    request<DemoOrder>(
      "/demo-orders",
      "POST",
      { offer_id, request_id, recipient, city, promo, spend, months },
      true,
    ),
  confirmOrder: (id: string, scenario: "approve" | "decline", bank: Bank) =>
    request<DemoOrder>(
      "/demo-orders/" + id + "/confirm",
      "POST",
      { scenario, bank },
      true,
    ),

  reviews: (id: string) =>
    list<{ id: string; rating: number; comment: string; full_name: string }>(
      "/products/" + id + "/reviews",
    ),
  questions: (id: string) =>
    list<{
      id: string;
      question: string;
      full_name: string;
      answers: { id: string; answer: string; full_name: string }[] | null;
    }>("/products/" + id + "/questions"),
  answer: (id: string, answer: string) =>
    request("/questions/" + id + "/answers", "POST", { answer }, true),
  review: (product_id: string, rating: number, comment: string) =>
    request("/reviews", "POST", { product_id, rating, comment }, true),
  question: (product_id: string, question: string) =>
    request("/questions", "POST", { product_id, question }, true),
  subscriptions: () =>
    list<{ store_id: string; store_name: string; store_slug: string }>(
      "/store-subscriptions",
      true,
    ),
  subscribe: (id: string, remove: boolean) =>
    request(
      "/stores/" + id + "/subscribe",
      remove ? "DELETE" : "POST",
      undefined,
      true,
    ),

  shops: () => list<Shop>("/stores"),
  stats: () =>
    list<{
      store_id: string;
      offer_count: number;
      product_count: number;
      cheapest_wins: number;
    }>("/stores/analytics"),
  drops: () =>
    list<{
      product_id: string;
      current_price: number;
      average_price: number;
      drop_percent: number;
    }>("/discovery/price-drops?limit=100"),
  suggestions: async (auth: boolean): Promise<Suggestion[]> =>
    auth
      ? (
          await list<Omit<Suggestion, "price"> & { cheapest_price: number }>(
            "/recommendations?limit=10",
            true,
          )
        ).map((x) => ({ ...x, price: x.cheapest_price }))
      : (
          await list<Omit<Suggestion, "price"> & { min_price: number }>(
            "/discovery/trending?limit=40",
          )
        ).map((x) => ({ ...x, price: x.min_price })),

  search: (q: string, c: string, offset: number, store = "") =>
    list<Hit>(
      "/search?" +
        new URLSearchParams({
          q,
          sort: "title",
          limit: "100",
          offset: String(offset),
          ...(store ? { store_id: store } : {}),
          ...(c ? { category_id: c } : {}),
        }),
    ),
  categories: () => list<{ id: string; name: string }>("/categories"),
  product: (id: string) => request<Product>("/products/" + id),
  offers: (id: string) => list<Offer>("/products/" + id + "/offers"),
  history: (id: string) => list<Point>("/offers/" + id + "/history"),
  compare: (ids: string[]) =>
    list<Comparison>("/products/compare?ids=" + ids.join(",")),
  favorites: () => list<Favorite>("/favorites", true),
  favorite: (id: string, remove: boolean) =>
    remove
      ? request("/favorites/" + id, "DELETE", undefined, true)
      : request("/favorites", "POST", { product_id: id }, true),
  alerts: () => list<Alert>("/alerts", true),
  alert: (product_id: string, target_price: number) =>
    request("/alerts", "POST", { product_id, target_price }, true),
  remove: (id: string) => request("/alerts/" + id, "DELETE", undefined, true),
  me: () =>
    request<{ user: Model["User"] }>("/users/me", "GET", undefined, true),
  login: async (body: Model["LoginRequest"] | Model["RegisterRequest"]) => {
    const result = await request<Model["AuthResponse"]>(
      "/auth/" + ("full_name" in body ? "register" : "login"),
      "POST",
      body,
    );
    if (!result.token) throw Error("Не получен токен");
    sessionStorage.setItem("jwt", result.token);
  },
};
