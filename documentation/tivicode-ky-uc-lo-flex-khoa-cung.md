# Ký ức + Lò — full chiều cao, cuộn trong khối (giống NGHIÊN CỨU / THƯ VIỆN)

Cursor **Plan mode** có thể chặn sửa HTML trực tiếp — dán tay vào [`tivicode-subapp.html`](../ai-fortress/apps/ui/public/tivicode-subapp.html) hoặc bật **Agent mode**.

## Ý tưởng (khóa cứng)

- Mỗi `layer` tab: thêm **`flex flex-col min-h-0`** để flex con **`flex-1 min-h-0`** nhận đúng chiều cao còn lại.
- **Ký ức:** phần trên (`shrink-0`), **`#ltv-list`** đổi thành vùng **`flex-1 min-h-0 overflow-y-auto`** (bỏ `ltv-list-wrap` + `max-height: 220px` cho list).
- **Lò:** header + hint `shrink-0`, toàn bộ form trong **`.kaggle-scroll`** = `flex-1 min-h-0 overflow-y-auto`.
- **NGHIÊN CỨU:** thêm `min-h-0` cho layer và cho `#research-chat-log` (`flex-1 min-h-0`).
- **THƯ VIỆN:** `#lib-list` thêm `flex-1 min-h-0 overflow-y-auto`.

## 1. CSS — thêm trước `</style>`

```css
        #col1-layer4.layer,
        #col1-layer5.layer {
            min-height: 0;
        }
        #col1-layer4 .ltv-panel--fill {
            flex: 1 1 0;
            min-height: 0;
            display: flex;
            flex-direction: column;
            gap: 8px;
            overflow: hidden;
        }
        #col1-layer4 .ltv-scroll-list {
            flex: 1 1 0;
            min-height: 0;
            overflow-y: auto;
            margin-top: 4px;
            border: 1px solid #2b3444;
            border-radius: 6px;
            padding: 6px;
            background: rgba(0, 0, 0, 0.35);
        }
        #col1-layer5 .kaggle-panel--fill {
            flex: 1 1 0;
            min-height: 0;
            display: flex;
            flex-direction: column;
            overflow: hidden;
            gap: 8px;
        }
        #col1-layer5 .kaggle-scroll {
            flex: 1 1 0;
            min-height: 0;
            overflow-y: auto;
            display: flex;
            flex-direction: column;
            gap: 8px;
            padding-right: 4px;
        }
```

## 2. Sửa class từng layer

| Khối | Thêm / đổi |
|------|----------------|
| `#col1-layer2` | class `layer gap-3` → `layer gap-3 flex flex-col min-h-0` |
| `#research-chat-log` | thêm `min-h-0` (giữ `flex-1 overflow-y-auto`) |
| `#col1-layer3` | → `layer gap-2 flex flex-col min-h-0` |
| `#lib-list` | thêm `flex-1 min-h-0 overflow-y-auto` |
| `#col1-layer4` | → `layer gap-2 flex flex-col min-h-0` |
| `.ltv-panel` | thêm class `ltv-panel--fill` và bọc logic: panel = flex column overflow hidden |
| Các block trên `#ltv-list` trong tab Ký ức | thêm `shrink-0` vào từng hàng (tiêu đề, ul, stats, input, nút, ô tìm) |
| `#ltv-list` | class `ltv-list-wrap` → `ltv-scroll-list` |
| `#col1-layer5` | → `layer gap-2 flex flex-col min-h-0` |
| Panel Kaggle ngoài cùng | thêm `kaggle-panel--fill` + `flex flex-col`; bọc input/nút trong `div.kaggle-scroll` |

Chi tiết HTML mẫu **giống đã gửi trong chat** (Agent): `ltv-panel ltv-panel--fill`, `#ltv-list` chỉ còn `ltv-scroll-list`; Lò: `kaggle-panel--fill` + `kaggle-scroll` bọc toàn bộ field.

## 3. Lưu ý

- Nếu đã thêm **thanh % Ký ức** (`ltv-quota-wrap`), đặt nó trong nhóm **`shrink-0`** phía trên `#ltv-list`.
- `.layer` mặc định có `overflow-y: auto` — với layout flex sâu, nên để **cuộn chính trong** `ltv-scroll-list` / `kaggle-scroll`; nếu vẫn cuộn cả layer, có thể thêm rule: `#col1-layer4.layer, #col1-layer5.layer { overflow: hidden; }` (tuỳ thử).

Sau khi dán: reload TiviCode, kéo cửa sổ — **Ký ức** và **Lò** phải **ăn hết chiều cao tab**, list/form **kéo lên xuống** trong khung.
