# dubdubom.com.ua

Генератор статичного сайту. Потрібен лише Go, залежностей немає.

    go run . -out public             # чернетка: noindex, відкриті питання підсвічено
    go run . -out public -release    # для публікації: не збереться, доки є питання
    go run . -preview preview.html   # усі сторінки в одному файлі для перегляду
    go test ./...

- `templates/pages.html`: тексти сторінок. Непідтверджені факти позначено `{{todo "..."}}`.
- `main.go`: список сторінок, заголовки, описи, телефон, старі адреси.
- `photos/`: фото робіт (jpg, png, webp). Потрапляють у «Наші роботи».

Файл `_redirects` розуміє Cloudflare Pages. Перехід з http і з адреси без www
на https://www.dubdubom.com.ua/ налаштовується окремо, правилом у Cloudflare.

Ще не зроблено: завантаження фото з Google Диска та публікація на Cloudflare.
