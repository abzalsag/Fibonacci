import { useEffect, useRef, useState, type ComponentType } from "react";
import {
  ArrowUp,
  ArrowUpRight,
  Mic,
  RotateCcw,
  Volume2,
  X,
} from "lucide-react";
import { api, type Product } from "./api";
import "./leo.css";
type Answer = Awaited<ReturnType<typeof api.leo>>;
type Turn = { q: string; a?: Answer; failed?: boolean };
type Listener = {
  lang: string;
  start(): void;
  abort(): void;
  onresult: (e: {
    results: ArrayLike<ArrayLike<{ transcript: string }>>;
  }) => void;
  onerror: () => void;
  onend: () => void;
};
type Recognizer = new () => Listener;
const speech = window as Window & {
  SpeechRecognition?: Recognizer;
  webkitSpeechRecognition?: Recognizer;
};
const Recognize = speech.SpeechRecognition || speech.webkitSpeechRecognition;
export function Leo({
  Photo,
}: {
  Photo: ComponentType<{ p: Pick<Product, "title" | "image_url"> }>;
}) {
  const modal = useRef<HTMLDialogElement>(null),
    field = useRef<HTMLInputElement>(null),
    body = useRef<HTMLDivElement>(null),
    mic = useRef<Listener | null>(null),
    latest = useRef<HTMLDivElement>(null);
  const [text, set] = useState(""),
    [turns, update] = useState<Turn[]>([]),
    [kk, lang] = useState(true),
    [listening, listen] = useState(false),
    [warning, warn] = useState("");
  const last = turns.at(-1),
    busy = !!last && !last.a && !last.failed;
  const t = (k: string, r: string) => (kk ? k : r);
  const examples = kk
    ? ["Ноутбук керек", "Айфон 16 128 ГБ", "Nike аяқ киім"]
    : ["Подбери ноутбук", "Айфон 16 128 ГБ", "Кроссовки Nike"];
  function stop() {
    const m = mic.current;
    mic.current = null;
    m?.abort();
    window.speechSynthesis?.cancel();
  }
  useEffect(() => () => stop(), []);
  useEffect(() => {
    if (body.current && latest.current)
      body.current.scrollTop +=
        latest.current.getBoundingClientRect().top -
        body.current.getBoundingClientRect().top -
        12;
  }, [turns]);
  function say(a: Answer) {
    if (!window.speechSynthesis) return;
    const voice = new SpeechSynthesisUtterance(a.reply);
    voice.lang = a.language === "kk" ? "kk-KZ" : "ru-RU";
    window.speechSynthesis.cancel();
    window.speechSynthesis.speak(voice);
  }
  async function ask(value: string, spoken = false) {
    const q = value.trim();
    if (!q || busy) return;
    const history = turns.filter((x) => !x.failed).slice(-11);
    update([...history, { q }]);
    set("");
    warn("");
    try {
      const [a] = await Promise.all([
        api.leo(q, history.at(-1)?.a?.context || "", kk ? "kk" : "ru"),
        new Promise((resolve) => setTimeout(resolve, 360)),
      ]);
      lang(a.language === "kk");
      update([...history, { q, a }]);
      if (spoken && modal.current?.open) say(a);
    } catch {
      update([...history, { q, failed: true }]);
    }
  }
  function dictate() {
    if (!Recognize || busy) return;
    if (mic.current) {
      stop();
      listen(false);
      return;
    }
    warn("");
    window.speechSynthesis?.cancel();
    const problem = () => {
      listen(false);
      warn(
        t(
          "Микрофон қолжетімсіз. Сұрағыңызды жазыңыз.",
          "Микрофон недоступен. Введите вопрос.",
        ),
      );
    };
    try {
      const r = new Recognize();
      mic.current = r;
      r.lang = kk ? "kk-KZ" : "ru-RU";
      r.onresult = (e) => {
        if (mic.current === r) {
          const q = e.results[0][0].transcript.trim();
          if (q.length > 240) set(q.slice(0, 240));
          else void ask(q, true);
        }
      };
      r.onend = () => {
        if (mic.current === r) {
          mic.current = null;
          listen(false);
        }
      };
      r.onerror = () => {
        if (mic.current === r) problem();
      };
      listen(true);
      r.start();
    } catch {
      mic.current = null;
      problem();
    }
  }
  return (
    <>
      <button
        className="leoLaunch"
        aria-label="Leo"
        onClick={() => {
          modal.current?.showModal();
          field.current?.focus();
        }}
      >
        <img src="/leo.webp" alt="" />
        Leo
      </button>
      <dialog
        ref={modal}
        className="leo"
        aria-label="Leo"
        onClose={() => {
          stop();
          listen(false);
        }}
        onClick={(e) => {
          if (e.target === modal.current) modal.current.close();
        }}
      >
        <div className="leoShell">
          <div className="leoHead">
            <img src="/leo.webp" alt="" />
            <div>
              <strong>Leo</strong>
              <small>{t("Fibonacci көмекшісі", "Помощник Fibonacci")}</small>
            </div>
            <button disabled={listening || busy} onClick={() => lang(!kk)}>
              {kk ? "RU" : "ҚАЗ"}
            </button>
            <button
              aria-label={t("Жабу", "Закрыть")}
              onClick={() => modal.current?.close()}
            >
              <X />
            </button>
          </div>
          <div ref={body} className="leoBody" aria-live="polite">
            {!turns.length ? (
              <div className="leoWelcome">
                <img src="/leo.webp" alt="" />
                <h2>{t("Сәлем! Мен Leo-мын", "Привет! Я Leo")}</h2>
                <p>
                  {t(
                    "Бүгін не іздейміз? Тауарды атаңыз немесе бюджетіңізді айтыңыз.",
                    "Что ищем сегодня? Назовите товар или укажите бюджет.",
                  )}
                </p>
                {examples.map((q) => (
                  <button disabled={listening} key={q} onClick={() => ask(q)}>
                    {q}
                    <ArrowUpRight />
                  </button>
                ))}
              </div>
            ) : (
              turns.map(({ q, a, failed }, i) => (
                <div
                  className="leoTurn"
                  key={i}
                  ref={i === turns.length - 1 ? latest : null}
                >
                  <button
                    className="leoQuestion"
                    onClick={() => {
                      set(q);
                      field.current?.focus();
                    }}
                  >
                    {q}
                  </button>
                  {failed ? (
                    <button onClick={() => ask(q)}>
                      {t("Қайталау", "Повторить")}
                      <RotateCcw />
                    </button>
                  ) : !a ? (
                    <div className="leoThinking">
                      <img src="/leo.webp" alt="" />
                      {t("Ойланып жатырмын…", "Думаю…")}
                    </div>
                  ) : (
                    <>
                      <div className="leoAnswer">
                        <p>{a.reply}</p>
                        {window.speechSynthesis && (
                          <button
                            aria-label={t("Тыңдау", "Озвучить")}
                            onClick={() => say(a)}
                          >
                            <Volume2 />
                          </button>
                        )}
                      </div>
                      {a.items.map((p) => (
                        <a
                          key={p.id}
                          href={"#product/" + p.id}
                          className="leoItem"
                          onClick={() => modal.current?.close()}
                        >
                          <Photo p={p} />
                          <div>
                            <strong>{p.title}</strong>
                            <small>
                              {p.lowest_price.toLocaleString("ru-RU")} ₸
                            </small>
                          </div>
                          <ArrowUpRight />
                        </a>
                      ))}
                    </>
                  )}
                </div>
              ))
            )}
            {!!turns.length && !busy && (
              <button
                className="leoReset"
                onClick={() => {
                  stop();
                  listen(false);
                  update([]);
                  set("");
                  field.current?.focus();
                }}
              >
                <RotateCcw />
                {t("Жаңа әңгіме", "Новый диалог")}
              </button>
            )}
          </div>
          {(warning || listening) && (
            <small className="leoHint">
              {warning || t("Тыңдап тұрмын…", "Слушаю…")}
            </small>
          )}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              ask(text);
            }}
          >
            <input
              aria-label="Leo"
              maxLength={240}
              ref={field}
              value={text}
              onChange={(e) => set(e.target.value)}
              placeholder={t("Leo-дан сұраңыз…", "Спросите Leo…")}
            />
            {Recognize && (
              <button
                type="button"
                className="leoMic"
                disabled={busy}
                aria-pressed={listening}
                aria-label={t("Микрофон", "Микрофон")}
                onClick={dictate}
              >
                <Mic />
              </button>
            )}
            <button
              disabled={busy || listening || !text.trim()}
              aria-label={t("Жіберу", "Отправить")}
            >
              <ArrowUp />
            </button>
          </form>
        </div>
      </dialog>
    </>
  );
}
