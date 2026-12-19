import { useState } from "react";
import type { Deal } from "./api";
const money = (amount: number) =>
  amount.toLocaleString("ru-RU", { maximumFractionDigits: 2 }) + " ₸";
export function Schedule({ total, months }: { total: number; months: number }) {
  if (!months) return null;
  const cents = Math.round(total * 100),
    base = Math.floor(cents / months),
    last = cents - base * (months - 1);
  return (
    <div className="demoSchedule">
      <strong>
        {money(base / 100)} × {months} мес.
      </strong>
      {base !== last && (
        <small>Последний платёж с учётом округления: {money(last / 100)}</small>
      )}
      <small>Демо Pascal · сумма {money(total)} · без списаний</small>
    </div>
  );
}
export function Plan({
  deal,
  total,
  value,
  onChange,
}: {
  deal: Deal;
  total: number;
  value?: number;
  onChange?: (v: number) => void;
}) {
  const [selected, set] = useState(0);
  if (!deal.terms?.length) return null;
  const term = value ?? selected;
  return (
    <div className="termBox">
      <strong>Рассрочка · Pascal</strong>
      <div>
        {[0, ...deal.terms].map((n) => (
          <button
            key={n}
            type="button"
            aria-pressed={term === n}
            onClick={() => (onChange ? onChange(n) : set(n))}
          >
            {n ? n + " мес." : "Сразу"}
          </button>
        ))}
      </div>
      {term ? (
        <Schedule total={total} months={term} />
      ) : (
        <small>Демонстрационный расчёт без оформления кредита</small>
      )}
      {term > 0 && !onChange && (
        <a href={"#checkout/" + deal.product_id + "/" + term}>
          Продолжить · демо
        </a>
      )}
    </div>
  );
}
