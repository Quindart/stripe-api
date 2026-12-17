## 📝 Mô tả (Description)
<!-- Tóm tắt ngắn gọn PR này làm gì và tại sao cần thay đổi này. -->


## 🔗 Issue / Ticket liên quan
<!-- Đính kèm link Jira, Linear, hoặc GitHub Issue (ví dụ: Closes #123) -->
- Closes #

## 🛠️ Loại thay đổi (Type of Change)
<!-- Đánh dấu [x] vào mục phù hợp -->
- [ ] 🐛 Bug fix (sửa lỗi không làm thay đổi logic hiện tại)
- [ ] ✨ New feature (thêm tính năng mới)
- [ ] 💥 Breaking change (thay đổi làm ảnh hưởng đến tính tương thích ngược)
- [ ] ♻️ Refactor / Performance (cải thiện code/hiệu năng, không đổi behavior)
- [ ] 📝 Documentation / Config (cập nhật tài liệu, CI/CD, cấu hình)

## 🧪 Cách kiểm thử (How Has This Been Tested?)
<!-- Mô tả các bước hoặc kịch bản bạn đã test để đảm bảo code chạy đúng. -->
- [ ] Unit Test / Integration Test
- [ ] Test thủ công trên môi trường local / staging

**Chi tiết kịch bản test:**
1. ...
2. ...

## 📸 Ảnh chụp màn hình / Logs (nếu có)
<!-- Đính kèm ảnh UI trước/sau hoặc log API response nếu liên quan. -->


## ✅ Checklist trước khi merge
- [ ] Code tuân thủ convention và đã chạy linter/formatter của dự án.
- [ ] Không để sót `console.log`, `fmt.Println` debug hoặc code thừa.
- [ ] Đã cập nhật tài liệu / API docs (Swagger/OpenAPI) nếu có thay đổi endpoint.
- [ ] Đã cập nhật `memory/` và rule (`AGENTS.md`, `docs/rules/`) nếu thay đổi trạng thái dự án hoặc convention.
- [ ] Đã kiểm tra kỹ các biến môi trường (`.env.example`) hoặc database migration (nếu có).
