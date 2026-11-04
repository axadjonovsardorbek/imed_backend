# Premium fan bo'yicha: admin panel uchun o'zgarishlar (T-12)

Premium endi 3 ta qat'iy paket emas, **fan (modul) bo'yicha** sotiladi. Premium narxi fanning o'zida saqlanadi. Narx qo'yilgan fan mobil ilovaning Premium ekranida kartochka bo'lib chiqadi va uning barcha kurslarini ochadi. Modullar soni cheklanmagan.

## 1. Fan formasi

`POST /web/subject` va `PUT /web/subject/:id/update` body'siga qo'shildi:

```json
{
  "name": { "uz": "Fundamental fanlar", "ru": "…", "en": "…" },
  "image_url": "…",
  "order_num": 1,
  "premium_price": 50000,
  "premium_duration_months": 1
}
```

| Maydon | Formada | Qoida |
|--------|---------|-------|
| `premium_price` | «Premium narxi (so'm / oy)» | 0 yoki bo'sh bo'lsa fan premiumsiz |
| `premium_duration_months` | Ko'rsatmasa ham bo'ladi | TZ bo'yicha 1, yuborilmasa 1 |

- Tahrirlashda bu maydonlar yuborilmasa, eski qiymat saqlanadi.
- `GET /web/subject` va `GET /web/subject/:id` javobida ham bor. Fanlar jadvaliga «Premium narxi» ustunini qo'shing (0 bo'lsa «—»).
- Formadagi eski «Premium paket» tanlovini olib tashlang.

Kurs qaysi modulga kirishi uning fani bilan aniqlanadi. Masalan, Anatomiya kursini «Fundamental fanlar» faniga qo'ysangiz, u Fundamental premium bilan ochiladi.

## 2. Premium sahifasi

Alohida Premium sahifasi kerak emas, narx fan formasida qo'yiladi. Sahifani menyudan olib tashlang.

`GET` va `PUT /web/premium/settings` vaqtincha ishlaydi (`PUT` narxni shu paketdagi fanlarga ham yozadi), keyingi bosqichda o'chiriladi.

## 3. Buyurtmalar

`GET /web/order` va `GET /web/order/:id` da qo'shildi: `subject_id`, `subject_name`.

| Holat | Jadvalda |
|-------|----------|
| `order_type: "course"` | Avvalgidek kurs nomi |
| `order_type: "premium"`, `subject_name` bor | «Premium: <subject_name>» |
| `order_type: "premium"`, `subject_name: null` | «Premium» (modullardan oldingi umumiy premium) |

## 4. Foydalanuvchi

`GET /web/user/:id` dagi `packages` endi fanlar bo'yicha:

```json
"packages": [
  { "subject_id": "…", "name": "Fundamental fanlar", "is_active": true,  "until": "2026-11-29T13:00:00+05:00" },
  { "subject_id": "…", "name": "Klinik fanlar",      "is_active": false, "until": null }
]
```

Foydalanuvchi sahifasida har modul uchun qator: nom, «Faol · DD.MM.YYYY gacha» yoki «Yo'q».

## 5. Ishga tushirishdan oldin

1. Hozirgi «Klinik fanlarrr» va «Preklinik fanlar» fanlariga narx qo'ying.
2. «Fundamental fanlar» fanini yarating, narx qo'ying va Anatomiya kabi kurslarni unga biriktiring.
3. Premiumga kirmasligi kerak bo'lgan fanlarda (Marketing) narx 0 qolsin.
