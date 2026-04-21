# Kaggle CLI — xác thực và môi trường

Áp dụng cho máy chạy orchestrator (`:8787`) và cho thợ code cài `pip install kaggle`.

## Bước 1 — Đặt `kaggle.json`

Sau khi tải `kaggle.json` từ Kaggle, không để lung tung.

**Linux / macOS**

```bash
mkdir -p ~/.kaggle
cp kaggle.json ~/.kaggle/
chmod 600 ~/.kaggle/kaggle.json
```

**Windows**

Đặt file vào `%USERPROFILE%\.kaggle\kaggle.json` (thư mục `.kaggle` trong profile user).

**Dự án AI Fortress (khuyến nghị cho orchestrator)**

Đặt `kaggle.json` trong `ai-fortress/.kaggle/` và set:

```bash
export KAGGLE_CONFIG_DIR=./.kaggle
```

(Đường dẫn tương đối thường resolve từ thư mục gốc monorepo; orchestrator đã hỗ trợ `KAGGLE_CONFIG_DIR`.)

## Bước 2 — Biến môi trường (tuỳ chọn)

Trong `.env` của dự án (không commit secret):

```env
KAGGLE_USERNAME=ten_dang_nhap
KAGGLE_KEY=ma_bi_mat
```

Một số công cụ đọc cặp này thay cho file JSON; CLI chính thức vẫn ưu tiên `kaggle.json` trong thư mục config.

## Kiểm tra đường truyền

Trên PATH phải có lệnh `kaggle`:

```bash
kaggle kernels list -m --csv
```

API orchestrator tương ứng: `GET /api/kaggle/list-m` (gọi cùng kiểu lệnh trên server).

## Tham chiếu giấy phép

Xem [Apache 2.0 — Kaggle](third-party/apache-2.0-kaggle.txt).
