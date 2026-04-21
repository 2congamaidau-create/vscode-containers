# TiviCode cột trái — chữ gấp đôi, đậm, dễ đọc

Áp dụng vào [`ai-fortress/apps/ui/public/tivicode-subapp.html`](../ai-fortress/apps/ui/public/tivicode-subapp.html).

## Bước 1 — Chèn CSS (trước `</style>` trong `<head>`)

Tìm đoạn kết thúc theme `body[data-mha-theme="red"] header { ... }` rồi dán **ngay sau** dấu `}` đó (và trước `</style>`):

```css
        /* Cột trái: chữ gấp đôi + đậm, dễ đọc (Chrome/Edge dùng zoom) */
        aside.tivicode-col1 {
            flex: 0 0 auto;
            width: 400px;
            min-width: 400px;
            max-height: 100%;
            min-height: 0;
            display: flex;
            flex-direction: column;
            font-weight: 700;
            -webkit-font-smoothing: antialiased;
            zoom: 2;
        }
        aside.tivicode-col1 .mha-tab,
        aside.tivicode-col1 button,
        aside.tivicode-col1 .font-black {
            font-weight: 900 !important;
        }
        aside.tivicode-col1 input,
        aside.tivicode-col1 select,
        aside.tivicode-col1 textarea {
            font-weight: 700;
        }
        aside.tivicode-col1 .layer-container {
            flex: 1 1 0;
            min-height: 0;
            min-width: 0;
        }
        aside.tivicode-col1 .layer {
            overflow: hidden !important;
            min-width: 0;
            min-height: 0;
            gap: 0.35rem;
        }
        aside.tivicode-col1 .layer-scroll {
            flex: 1 1 0;
            min-height: 0;
            overflow-y: auto;
            overflow-x: hidden;
        }
        aside.tivicode-col1 .mha-tab {
            padding: 5px 2px;
            font-size: 8px;
            letter-spacing: 0.04em;
        }
        @supports not (zoom: 1) {
            aside.tivicode-col1 {
                zoom: unset;
                font-size: 22px;
            }
        }
```

## Bước 2 — Đổi thẻ `<aside>` cột trái

**Tìm:**

```html
<aside class="w-[400px] h-full flex flex-col shrink-0 armor-panel">
```

**Thay bằng:**

```html
<aside class="h-full armor-panel tivicode-col1">
```

## Bước 3 — Chat cố vấn: thanh cuộn trong khối (không vỡ layout sau zoom)

1. Trên `div` bọc “Doi thoai AI Co Van”, thêm `min-h-0` vào class (đã có `flex-1 ... flex flex-col gap-2`).

2. Trên dòng tiêu đề “Doi thoai…”, thêm `shrink-0`.

3. Trên `div.bg-black/40` bọc camera, thêm `shrink-0`.

4. **`#advisor-chat-log`:** đổi class từ `flex-1 ... overflow-y-auto` thành `layer-scroll` (giữ các class màu/size còn lại).

5. Hàng nút mic / input gửi: thêm `shrink-0` vào `div.flex.gap-1.items-center` bọc chúng.

## Bước 4 (khuyến nghị) — Tab NGHIÊN CỨU

- `#research-chat-log`: dùng class `layer-scroll`, bỏ `flex-1 overflow-y-auto`.
- `textarea#raw-input` và hàng input gửi: thêm `shrink-0`.

## Bước 5 (khuyến nghị) — Tab THƯ VIỆN / KÝ ỨC / LÒ

- Tab có nhiều nội dung: bọc phần giữa trong `div.layer-scroll` hoặc gắn `layer-scroll` + `min-h-0` cho panel Kaggle / `ltv-panel`.

---

**Ghi chú:** `zoom: 2` làm cột **hiển thị rộng gấp đôi** (~800px) trên Chrome/Edge. Nếu tràn màn hình, giảm `width` / `min-width` của `aside.tivicode-col1` (ví dụ `360px`).

**Để AI sửa file trực tiếp:** trong Cursor bật **Agent mode** (tắt Plan-only) rồi nhắn: *áp dụng documentation/tivicode-col1-chu-to-gap-doi.md vào tivicode-subapp.html*.
