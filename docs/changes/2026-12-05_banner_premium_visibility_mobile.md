# Banner va premium ko'rinishi: mobil ilova uchun o'zgarishlar

BANNER_API.md va PREMIUM_VISIBILITY_API.md bo'yicha qilindi.

## 1. Banner

`GET /mobile/banner` (matnlar `Accept-Language` bo'yicha)

```json
{
  "data": [
    {
      "id": "uuid",
      "label": "Yangi mavzular",
      "title": "Biokimyo: fermentlar va metabolizm",
      "cta_text": "20 ta mavzu",
      "background": { "type": "gradient", "colors": ["#0B1D4F", "#1E56D6", "#31D0FC"], "angle": 120 },
      "artwork_url": "https://…/mol.png",
      "target": { "type": "course", "id": "course-uuid" },
      "order_num": 1,

      "description": null,
      "image_url": null,
      "link_url": ""
    }
  ]
}
```

- `background`: `{type:"gradient", colors, angle}` yoki `{type:"image", image_url}`. Eski bannerlarda rasmi `image` turida keladi.
- `target.type`: `course` | `lesson` | `subject` (`id` bilan), `page` (`page` bilan), `premium` (`id` ixtiyoriy), `url` (`url` bilan), `none`. Kalitlar BANNER_API.md dagidek.
- `label`, `cta_text`, `artwork_url` `null` bo'lishi mumkin.
- Server faqat faol va muddati ichidagi bannerlarni qaytaradi.
- O'chirilgan kurs, dars yoki fanga ishora qilgan bannerda `target` `{ "type": "none" }` bo'lib keladi. O'chirilgan fanga ishora qilgan premium banner `{ "type": "premium" }` bo'lib, `id` siz keladi.
- `description`, `image_url`, `link_url` Store'dagi eski versiyalar uchun qoldi (BANNER_API.md, «Ilovaga ta'siri»). Yangi ilova ularni o'qimaydi.
- `GET /mobile/banner/:id` ham shu shaklda.

«Ilova yangilandi» kartasi uchun backendda alohida endpoint yo'q: hujjatdagi 1-variant bo'yicha ilovaning o'zida qilinadi.

## 2. Premium ko'rinishi

```http
GET /mobile/premium/visibility
Authorization: Bearer <access_token>
```

```json
{ "show_premium": true, "country": "UZ", "reason": "ok" }
```

| `reason` | Ma'nosi |
|----------|---------|
| `ok` | Ko'rsatiladi |
| `foreign_ip` | Hozirgi so'rov O'zbekistondan emas |
| `recent_foreign_login` | Oxirgi 3 ta kirish ichida chet el bor |

Server qoidalari:

- Davlat so'rov IP'si bo'yicha aniqlanadi (Cloudflare). Aniqlanmasa `country: ""` va `foreign_ip` qaytadi.
- Kirish deb faqat `otp/confirm` muvaffaqiyatli o'tgani hisoblanadi. `refresh` kirish hisoblanmaydi.
- Kirishlar 3 tadan kam bo'lsa, borlari tekshiriladi. Yangi foydalanuvchi premium ko'radi, `insufficient_history` qaytmaydi.
- Bu reliz chiqqanidan oldingi kirishlar yozilmagan. Shuning uchun hozir tizimda o'tirgan foydalanuvchida tarix bo'sh va faqat hozirgi IP tekshiriladi.
- Javob keshlanmaydi.

Ilova tomoni hujjatdagidek ishlaydi: ishga tushganda va fondan qaytganda chaqiriladi, oxirgi qiymat saqlanadi, xatoda saqlangan qiymat ishlatiladi, saqlangani bo'lmasa premium ko'rsatilmaydi.
