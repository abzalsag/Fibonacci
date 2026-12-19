import { useState } from "react";
import { type Product, type Deal, type Offer } from "./api";
import { catalogPhotos } from "./catalogPhotos";
const families: [RegExp, string, string][] = [
  [
    /iphone|galaxy [as]\d|pixel|redmi|xiaomi 14/i,
    "Смартфон",
    "Подходит для связи, съёмки и мобильных приложений. При сравнении учитывайте объём памяти и версию для вашего региона.",
  ],
  [
    /legion|tuf gaming|nitro|katana/i,
    "Игровой ноутбук",
    "Для игр и работы с графикой. Уточните модель видеокарты и объём оперативной памяти в выбранной комплектации.",
  ],
  [
    /macbook|ideapad|vivobook|pavilion|zenbook|inspiron/i,
    "Ноутбук",
    "Для работы с документами, учёбы и видеозвонков. У разных комплектаций могут отличаться процессор, память и накопитель.",
  ],
  [
    /airpods|buds|wh-1000|tune 770/i,
    "Беспроводные наушники",
    "Для музыки и звонков. Перед покупкой проверьте совместимость с телефоном и комплектацию.",
  ],
  [
    /charge 5/i,
    "Портативная колонка",
    "Для прослушивания музыки дома и в поездках. Уточните время работы от аккумулятора.",
  ],
  [
    /smart band|watch/i,
    "Носимое устройство",
    "Помогает следить за активностью и получать уведомления. При выборе учитывайте размер ремешка и совместимость со смартфоном.",
  ],
  [
    /playstation|xbox|switch/i,
    "Игровая консоль",
    "Для видеоигр. Сравните объём накопителя, количество контроллеров и состав комплекта.",
  ],
  [
    /canon/i,
    "Фотоаппарат",
    "Для фото и видео. Уточните, входит ли объектив в выбранный комплект.",
  ],
  [
    / tv |lg oled/i,
    "Телевизор",
    "Для просмотра фильмов и телепередач. Проверьте габариты с подставкой и тип настенного крепления.",
  ],
  [
    /robot vacuum/i,
    "Робот-пылесос",
    "Для автоматической уборки пола. Сравните комплектацию станции и наличие расходных материалов.",
  ],
  [
    /dyson/i,
    "Пылесос",
    "Для уборки пола и мебели. Проверьте, какие насадки входят в комплект.",
  ],
  [
    /washing machine/i,
    "Стиральная машина",
    "Для стирки белья. Сверьте глубину корпуса и максимальную загрузку.",
  ],
  [
    /refrigerator/i,
    "Холодильник",
    "Для хранения продуктов. При выборе учитывайте полезный объём и размеры ниши.",
  ],
  [
    /airfryer|easy fry/i,
    "Аэрогриль",
    "Для запекания продуктов горячим воздухом. Проверьте объём чаши и доступные режимы.",
  ],
  [
    /magnifica/i,
    "Кофемашина",
    "Для приготовления кофе дома. Уточните тип капучинатора и способы очистки.",
  ],
  [
    /microwave/i,
    "Микроволновая печь",
    "Для разогрева и разморозки продуктов. Уточните размер камеры и мощность.",
  ],
  [
    /purifier/i,
    "Очиститель воздуха",
    "Для очистки воздуха в помещении. Проверьте рекомендуемую площадь и наличие сменных фильтров.",
  ],
  [
    /air max|ultraboost|puma|new balance/i,
    "Кроссовки",
    "При выборе пары сравните длину стельки со своей стопой. Размерные сетки брендов могут отличаться.",
  ],
  [
    /hoodie|tracksuit|jacket/i,
    "Одежда",
    "Выберите размер по меркам производителя. Уточните состав ткани, посадку и рекомендации по уходу.",
  ],
  [
    /guitar/i,
    "Акустическая гитара",
    "Для занятий музыкой и аккомпанемента. Уточните, входят ли в комплект чехол и запасные струны.",
  ],
  [
    /dumbbells/i,
    "Гантели",
    "Для силовых тренировок. Уточните вес одной гантели и количество в комплекте.",
  ],
  [
    /scooter/i,
    "Электросамокат",
    "Для городских поездок. Сравните вес, запас хода и условия гарантии.",
  ],
];
export function ProductInfo({
  x,
  category,
  offers,
  count,
  reviews,
  questions,
}: {
  x: Product;
  category?: string;
  offers: Offer[];
  count: number;
  reviews: number;
  questions: number;
}) {
  const [tab, set] = useState(0);
  const [kind, text] = (families
    .find(([re]) => re.test(x.title))
    ?.slice(1) as string[]) || [
    category || "Товар",
    "Уточните комплектацию и условия гарантии у продавца.",
  ];
  const sorted = [...offers].sort((a, b) => a.price - b.price);
  const first = sorted[0],
    last = sorted.at(-1);
  const fmt = (n: number) => n.toLocaleString("ru-RU") + " ₸";
  const tips: [RegExp, string][] = [
    [
      /iphone|galaxy [as]\d|pixel|redmi|xiaomi 14/i,
      "Если снимаете много видео, заранее оцените, сколько места занимает медиатека. Проверьте поддержку вашей SIM-карты и условия обслуживания в Казахстане.",
    ],
    [
      /macbook|ideapad|vivobook|pavilion|zenbook|inspiron|legion|tuf|nitro|katana/i,
      "Для поездок важны вес и автономность. Если работаете за внешним монитором, проверьте разъёмы и совместимость с док-станцией.",
    ],
    [
      /buds|airpods|tune|wh-1000/i,
      "Для звонков на улице обратите внимание на работу микрофона в шумном месте. При долгом прослушивании особенно важны посадка и время работы без подзарядки.",
    ],
    [
      /watch|band/i,
      "Сверьте размер корпуса и обхват запястья. Уточните, какие уведомления и функции доступны с вашей версией операционной системы.",
    ],
    [
      /air max|ultraboost|puma|new balance|hoodie|jacket|tracksuit/i,
      "При заказе онлайн полезно уточнить, возможна ли примерка при получении и в какой срок магазин принимает обмен.",
    ],
    [
      /tv |oled|refrigerator|washing|microwave|airfryer|magnifica|easy fry/i,
      "Измерьте место установки с запасом для кабелей и вентиляции. Уточните у магазина стоимость доставки, подъёма и подключения.",
    ],
    [
      /dyson|vacuum|purifier/i,
      "Сравните стоимость обслуживания и узнайте, можно ли купить сменные фильтры отдельно. Для небольшой квартиры важен также уровень шума.",
    ],
    [
      /xbox|playstation|switch/i,
      "Проверьте, доступны ли нужные игры для этой версии приставки. Для совместной игры может понадобиться дополнительный контроллер.",
    ],
    [
      /guitar|scooter|dumbbell/i,
      "При выборе учитывайте вес и размеры изделия. Уточните, что входит в стоимость, а какие аксессуары придётся заказывать отдельно.",
    ],
    [
      /canon/i,
      "Для съёмки в поездках проверьте наличие запасного аккумулятора и карты памяти. Если у вас уже есть объективы, уточните совместимость крепления.",
    ],
    [
      /charge 5/i,
      "Для поездок сравните габариты и тип зарядного разъёма. При использовании на открытом воздухе уточните степень защиты от влаги.",
    ],
  ];
  const tip =
    tips.find(([re]) => re.test(x.title))?.[1] ||
    "Сравните условия доставки и возврата у выбранных продавцов.";
  const rows = [
    ["Тип", kind],
    ["Серия", x.title.match(/M[34]\b/)?.[0]],
    ["Тип экрана", x.title.match(/OLED|UHD/i)?.[0]],
    ["Бренд", x.brand],
    ["Модель", x.model || x.title],
    ["Категория", category],
    ["Память", x.title.match(/\d+GB/i)?.[0].replace("GB", " ГБ")],
    ["Диагональ", x.title.match(/\d+ inch/i)?.[0].replace(" inch", "″")],
    ["Загрузка", x.title.match(/\d+kg/i)?.[0]],
    ["Объём", x.title.match(/\d+L\b/i)?.[0]],
  ];
  return (
    <div className="facts">
      <div className="factbar">
        {["О товаре", "Описание", "Характеристики"].map((a, i) => (
          <button key={a} aria-pressed={i === tab} onClick={() => set(i)}>
            {a}
          </button>
        ))}
        <a href={"#reviews/" + x.id}>Отзывы ({reviews})</a>
        <a href={"#questions/" + x.id}>Вопросы ({questions})</a>
      </div>
      {tab === 0 ? (
        <div className="aboutPanel">
          <p>
            <strong>
              {kind} · {x.title}
            </strong>
            <br />
            {text.split(". ")[0]}.{" "}
            {rows
              .filter(
                ([k, v]) => v && !["Тип", "Категория", "Модель"].includes(k!),
              )
              .map(([k, v]) => k + " — " + v)
              .join(" · ")}
          </p>
          {first && last && (
            <p>
              <strong>Где купить</strong>
              <br />
              Предложений: {count}. Самая низкая цена в демокаталоге у{" "}
              {first.store_name} — {fmt(first.price)}.{" "}
              {last.price > first.price && (
                <>
                  Разница с самой высокой ценой составляет{" "}
                  {fmt(last.price - first.price)}.
                </>
              )}{" "}
              Выберите магазин ниже, чтобы посмотреть историю цены.
            </p>
          )}
        </div>
      ) : tab === 1 ? (
        <div className="aboutPanel">
          <p>
            <strong>{x.title}</strong>
            <br />
            {x.description &&
            x.description !== x.title + " - " + x.brand &&
            x.description !== x.title
              ? x.description + " "
              : ""}
            {text}
          </p>
          <p>
            <strong>На что обратить внимание</strong>
            <br />
            {tip}
          </p>
        </div>
      ) : (
        <dl>
          {rows.map(
            ([k, v]) =>
              v && (
                <div key={k}>
                  <dt>{k}</dt>
                  <dd>{v}</dd>
                </div>
              ),
          )}
        </dl>
      )}
    </div>
  );
}
export function Specials({ deals }: { deals: Deal[] }) {
  const selected = deals.filter((d) => d.code);
  if (!selected.length) return null;
  return (
    <div className="special">
      <h2>Товары по промокоду</h2>
      <div className="offersPlus">
        {selected.map((d) => (
          <a key={d.offer_id} href={"#product/" + d.product_id}>
            <img
              width="92"
              height="92"
              alt=""
              src={catalogPhotos[d.title.toLowerCase()]}
            />
            <div>
              <small>Pascal · {d.code}</small>
              <strong>{d.title}</strong>
              <b>
                {(
                  d.price - Math.floor((d.price * d.percent!) / 100)
                ).toLocaleString("ru-RU")}{" "}
                ₸
              </b>{" "}
              <del>{d.price.toLocaleString("ru-RU")} ₸</del>
            </div>
            <span>−{d.percent}%</span>
          </a>
        ))}
      </div>
    </div>
  );
}
