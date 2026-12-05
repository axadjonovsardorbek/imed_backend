# Banner: admin panel uchun o'zgarishlar

Banner matni endi rasmga chizilmaydi: ilova matnni o'zi chizadi, rasm faqat o'ng tomondagi bezak. Bosilganda ilova ichida qayerga o'tishini `target` belgilaydi. Banner muddat bilan yoqilib-o'chirilishi mumkin.

## 1. Banner formasi

`POST /web/banner` va `PUT /web/banner/:id/update` body'siga qo'shildi:

```json
{
  "title":    { "uz": "Biokimyo: fermentlar va metabolizm", "ru": "…", "en": "…" },
  "label":    { "uz": "Yangi mavzular", "ru": "…", "en": "…" },
  "cta_text": { "uz": "20 ta mavzu", "ru": "…", "en": "…" },
  "background": { "type": "gradient", "colors": ["#0B1D4F", "#1E56D6", "#31D0FC"], "angle": 120 },
  "artwork_url": "https://…/mol.png",
  "target": { "type": "course", "id": "course-uuid" },
  "is_active": true,
  "starts_at": "2026-12-01T00:00:00+05:00",
  "ends_at": "2026-12-31T23:59:59+05:00",
  "order_num": 1
}
```

| Maydon | Formada | Qoida |
|--------|---------|-------|
| `title` | «Sarlavha», 3 til | Avvalgidek majburiy. 2–3 qatorga sig'sin. |
| `label` | «Ustki yozuv», 3 til | Ixtiyoriy |
| `cta_text` | «Tugma matni», 3 til | Strelkasiz yozing, `→` ni ilova qo'shadi |
| `background` | «Fon» | Pastda |
| `artwork_url` | «Bezak rasmi» (yuklash) | Shaffof fonli PNG yoki SVG. Bo'sh bo'lsa faqat fon chiziladi. |
| `target` | «Bosilganda» | Pastda |
| `is_active` | «Faol» tugmachasi | Yuborilmasa `true` |
| `starts_at`, `ends_at` | «Boshlanishi», «Tugashi» | Ixtiyoriy, format `2026-12-01T00:00:00+05:00`. Tahrirlashda `""` muddatni olib tashlaydi. |

`description` va `image_url` (rasm ichida matn) eski ilovalar uchun qoldi. Yangi bannerlarda ularni to'ldirish shart emas.

Tahrirlashda yangi maydonlar yuborilmasa eski qiymati saqlanadi.

### `background`

```json
{ "type": "gradient", "colors": ["#0B1D4F", "#1E56D6", "#31D0FC"], "angle": 120 }
{ "type": "image", "image_url": "https://…/bg.jpg" }
```

- `gradient`: 2 yoki 3 ta rang, `#RRGGBB` formatida. `angle` yuborilmasa 120 bo'ladi. Formada rang tanlagich va burchak maydoni qiling.
- `image`: fon rasmi.

### `target`

Formada avval tur tanlanadi, keyin turiga qarab maydon chiqadi:

| `type` | Qo'shimcha maydon | Formada |
|--------|-------------------|---------|
| `course` | `id`, majburiy | Kurs tanlash |
| `lesson` | `id`, majburiy | Dars tanlash |
| `subject` | `id`, majburiy | Fan tanlash |
| `premium` | `id`, ixtiyoriy | Fan tanlash (bo'sh bo'lsa Premium ekrani ro'yxat boshidan ochiladi) |
| `page` | `page`, majburiy | Ro'yxatdan: `home`, `my_courses`, `rating`, `subjects`, `free_courses`, `notifications`, `profile` |
| `url` | `url`, majburiy | Havola, `https://` bilan |
| `none` | — | Bosilmaydi, tugma ham ko'rinmaydi |

`target` yuborilmasa: `link_url` bor bo'lsa `{ "type": "url" }`, yo'q bo'lsa `none`. Eski bannerlarning `link_url` qiymati ham shu tartibda `url` turiga ko'chirildi.

Noto'g'ri qiymatda `400` qaytadi, masalan `invalid target.page: …` yoki `background.colors must have 2 or 3 colors`.

## 2. Bannerlar jadvali

`GET /web/banner` va `GET /web/banner/:id` javobida yangi maydonlarning hammasi bor. Jadvalga «Holat» ustunini qo'shing:

| Holat | Shart |
|-------|-------|
| O'chirilgan | `is_active: false` |
| Rejalashtirilgan | `starts_at` kelajakda |
| Tugagan | `ends_at` o'tib ketgan |
| Faol | Qolgan hollarda |

Mobil ilova faqat faol bannerlarni oladi. Kurs, dars yoki fan o'chirilsa, unga ishora qilgan banner ilovada bosilmaydigan bo'lib qoladi.
