# Checklist kiểm tra giao diện

Tài liệu này là checklist đầy đủ các mục cần xác minh khi kiểm tra trực quan thiết kế web.

---

## 1. Kiểm tra bố cục (Layout)

### Tính toàn vẹn cấu trúc

- [ ] Header được cố định/định vị đúng ở đầu màn hình
- [ ] Footer nằm ở cuối màn hình hoặc cuối nội dung
- [ ] Vùng nội dung chính được căn giữa với độ rộng phù hợp
- [ ] Sidebar (nếu có) được định vị đúng
- [ ] Điều hướng (navigation) hiển thị đúng vị trí dự kiến

### Tràn nội dung (Overflow)

- [ ] Thanh cuộn ngang không hiển thị ngoài ý muốn
- [ ] Nội dung không tràn ra khỏi phần tử cha
- [ ] Hình ảnh nằm vừa trong container cha
- [ ] Bảng không vượt quá độ rộng container
- [ ] Khối code xuống dòng hoặc cuộn một cách phù hợp

### Căn chỉnh

- [ ] Các phần tử grid được phân bố đều
- [ ] Căn chỉnh các phần tử flex chính xác
- [ ] Căn lề văn bản (trái/giữa/phải) nhất quán
- [ ] Icon và văn bản được căn thẳng hàng theo chiều dọc
- [ ] Label và ô nhập của form được định vị đúng

---

## 2. Kiểm tra Typography (kiểu chữ)

### Khả năng đọc

- [ ] Cỡ chữ nội dung đủ lớn (khuyến nghị tối thiểu 16px)
- [ ] Chiều cao dòng (line height) phù hợp (khuyến nghị 1.5-1.8)
- [ ] Số ký tự mỗi dòng phù hợp (khuyến nghị 40-80 ký tự)
- [ ] Khoảng cách giữa các đoạn văn đủ rộng
- [ ] Phân cấp kích thước tiêu đề rõ ràng

### Xử lý văn bản

- [ ] Các từ dài xuống dòng hợp lý
- [ ] URL và code được xử lý đúng
- [ ] Không có văn bản bị cắt
- [ ] Dấu ba chấm (...) hiển thị đúng
- [ ] Quy tắc ngắt dòng theo từng ngôn ngữ hoạt động đúng

### Font

- [ ] Web font tải đúng
- [ ] Font dự phòng (fallback) phù hợp
- [ ] Độ đậm của font đúng như thiết kế
- [ ] Ký tự đặc biệt và emoji hiển thị đúng

---

## 3. Kiểm tra màu sắc & độ tương phản

### Khả năng truy cập (chuẩn WCAG)

- [ ] Văn bản nội dung: tỷ lệ tương phản từ 4.5:1 trở lên (AA)
- [ ] Văn bản lớn (18px+ in đậm hoặc 24px+): từ 3:1 trở lên
- [ ] Viền của phần tử tương tác: từ 3:1 trở lên
- [ ] Chỉ báo focus: đủ tương phản với nền

### Tính nhất quán của màu

- [ ] Màu thương hiệu được thống nhất
- [ ] Màu liên kết nhất quán
- [ ] Màu đỏ của trạng thái lỗi được thống nhất
- [ ] Màu xanh lá của trạng thái thành công được thống nhất
- [ ] Màu của trạng thái hover/active phù hợp

### Đa dạng về thị giác màu sắc

- [ ] Thông tin được truyền tải bằng hình dạng và văn bản, không chỉ bằng màu
- [ ] Biểu đồ và sơ đồ có cân nhắc đến người khiếm khuyết thị giác màu
- [ ] Thông báo lỗi không chỉ dựa vào màu sắc

---

## 4. Kiểm tra Responsive

### Mobile (~640px)

- [ ] Nội dung nằm vừa độ rộng màn hình
- [ ] Vùng chạm (touch target) từ 44x44px trở lên
- [ ] Văn bản có kích thước dễ đọc
- [ ] Không xuất hiện cuộn ngang
- [ ] Điều hướng thân thiện với mobile (hamburger menu, v.v.)
- [ ] Ô nhập của form dễ sử dụng

### Tablet (641px~1024px)

- [ ] Bố cục được tối ưu cho tablet
- [ ] Bố cục hai cột hiển thị phù hợp
- [ ] Kích thước hình ảnh phù hợp
- [ ] Việc hiện/ẩn sidebar phù hợp

### Desktop (1025px~)

- [ ] Có đặt độ rộng tối đa và không bị vỡ trên màn hình cực lớn
- [ ] Khoảng cách đủ rộng
- [ ] Bố cục nhiều cột hoạt động đúng
- [ ] Đã triển khai các trạng thái hover

### Chuyển đổi giữa các breakpoint

- [ ] Bố cục chuyển đổi mượt mà khi kích thước màn hình thay đổi
- [ ] Bố cục không bị vỡ ở các kích thước trung gian
- [ ] Không có nội dung bị mất hoặc bị lặp

---

## 5. Kiểm tra phần tử tương tác

### Nút (Button)

- [ ] Trạng thái mặc định rõ ràng
- [ ] Có trạng thái hover (desktop)
- [ ] Trạng thái focus rõ ràng về mặt hình ảnh
- [ ] Có trạng thái active (đang nhấn)
- [ ] Trạng thái disabled dễ phân biệt
- [ ] Trạng thái loading (nếu có)

### Liên kết (Link)

- [ ] Liên kết dễ nhận biết bằng mắt
- [ ] Liên kết đã truy cập (visited) dễ phân biệt (nếu cần)
- [ ] Có trạng thái hover
- [ ] Trạng thái focus rõ ràng

### Phần tử form

- [ ] Ranh giới ô nhập rõ ràng
- [ ] Độ tương phản của placeholder phù hợp
- [ ] Có phản hồi trực quan khi focus
- [ ] Hiển thị trạng thái lỗi
- [ ] Có chỉ báo trường bắt buộc
- [ ] Dropdown hoạt động đúng

---

## 6. Kiểm tra hình ảnh & media

### Hình ảnh

- [ ] Hình ảnh hiển thị với kích thước phù hợp
- [ ] Giữ nguyên tỷ lệ khung hình
- [ ] Hỗ trợ hiển thị độ phân giải cao (@2x)
- [ ] Hiển thị khi hình ảnh tải thất bại
- [ ] Lazy loading hoạt động đúng

### Video & nội dung nhúng

- [ ] Video nằm vừa trong container
- [ ] Giữ nguyên tỷ lệ khung hình
- [ ] Nội dung nhúng có responsive
- [ ] iframe không bị tràn

---

## 7. Kiểm tra khả năng truy cập (Accessibility)

### Điều hướng bằng bàn phím

- [ ] Mọi phần tử tương tác đều truy cập được bằng phím Tab
- [ ] Thứ tự focus hợp lý
- [ ] Focus trap phù hợp (modal, v.v.)
- [ ] Có liên kết bỏ qua để đến nội dung chính (skip to content)

### Hỗ trợ trình đọc màn hình

- [ ] Hình ảnh có văn bản alt
- [ ] Form có label
- [ ] Nhãn ARIA được thiết lập phù hợp
- [ ] Phân cấp tiêu đề đúng (h1→h2→h3...)

### Chuyển động

- [ ] Hiệu ứng động không quá mức
- [ ] Hỗ trợ prefers-reduced-motion (nếu có thể)

---

## 8. Các vấn đề hiển thị liên quan đến hiệu năng

### Tải trang

- [ ] FOUT/FOIT của font ở mức tối thiểu
- [ ] Không xảy ra dịch chuyển bố cục (CLS)
- [ ] Không bị nhảy khi hình ảnh tải xong
- [ ] Skeleton screen phù hợp (nếu có)

### Hiệu ứng động (Animation)

- [ ] Hiệu ứng mượt mà (60fps)
- [ ] Không có vấn đề hiệu năng khi cuộn
- [ ] Các chuyển tiếp (transition) tự nhiên

---

## Ma trận ưu tiên

| Ưu tiên | Danh mục | Ví dụ |
|----------|----------|----------|
| P0 (Nghiêm trọng) | Làm hỏng chức năng | Các phần tử chồng lấp hoàn toàn, nội dung biến mất |
| P1 (Cao) | Vấn đề UX nghiêm trọng | Văn bản không đọc được, nút không thao tác được |
| P2 (Trung bình) | Vấn đề mức vừa | Lỗi căn chỉnh, khoảng cách không nhất quán |
| P3 (Thấp) | Vấn đề nhỏ | Lệch vị trí nhẹ, khác biệt màu nhỏ |

---

## Công cụ kiểm tra

### DevTools của trình duyệt

- Panel Elements: kiểm tra DOM và style
- Lighthouse: kiểm tra hiệu năng và khả năng truy cập
- Device toolbar: kiểm thử responsive

### Công cụ kiểm tra accessibility

- axe DevTools
- WAVE
- Color Contrast Analyzer

### Công cụ tự động hóa

- Playwright (so sánh ảnh chụp màn hình)
- Percy / Chromatic (Visual Regression Testing)
