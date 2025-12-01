# minidb

a simple cobra CLI app called miniDB
by Amir mohammad AbdollahPoor

## نصب و اجرا

```bash
go run . --help
```

یا برای نصب باینری:

```bash
go install ./...
minidb --help
```

## دستورات

| دستور | توضیح |
| --- | --- |
| `minidb upsert <KEY> <VALUE>` | ایجاد یا بروزرسانی رکورد |
| `minidb get <KEY>` | نمایش مقدار یک کلید |
| `minidb delete <KEY>` | حذف رکورد |
| `minidb list [KEY ...]` | لیست همه یا چند کلید مشخص |
| `minidb bulkupsert <K1> <V1> [<K2> <V2> ...]` | ثبت گروهی |
| `minidb count` | نمایش تعداد رکوردها |

### پردازش گروهی (Batch + Worker Pool)

- می‌توانید ورودی‌های زیاد را از طریق فایل نیز وارد کنید:

```bash
minidb bulkupsert --file seeds.txt --workers 4
```

هر خط فایل باید به شکل `<KEY> <VALUE>` باشد؛ مقدار می‌تواند شامل فاصله باشد. فلگ `workers--`
یک worker pool ساده را فعال می‌کند تا خطوط فایل به صورت همزمان پردازش شوند.

- ترکیب آرگومان‌های خط فرمان و فایل هم ممکنه. ترتیب نهایی همان ترتیبی است که در فایل/آرگومان اومده.

### نمونه خروجی

```
$ minidb upsert city tehran
KEY VALUE
city tehran

$ minidb list
KEY VALUE
city tehran
```

## ساختار

- `cmd/`
- `internal/storage`
- `data/minidb.json` (استوریج اصلی)

### ویژگی‌های اضافه (Optional Features)

- **قفل بین‌پردازه‌ای** با استفاده از `flock` برای جلوگیری از race در چند ترمینال.
- **کش درون‌حافظه‌ای** + قفل `RWMutex` برای سرعت بیشتر عملیات خواندن.
- **Batch/Worker Pool** برای پردازش فایل‌های بزرگ در دستور `bulkupsert`.
- **تست‌های Unit و E2E** با استفاده از `testify`.

## تست

```
go test ./...
```
###
Help of GPT and Stackoverflow was used for Testing , Chaching , using workers and creating a good Readme :))


