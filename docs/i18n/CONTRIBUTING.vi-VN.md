# Đóng góp cho OpenCodeReview

Kho lưu trữ này là bản fork cá nhân của [alibaba/open-code-review](https://github.com/alibaba/open-code-review). Quá trình phát triển, issue và pull request diễn ra tại đây, trong `oOSomnus/open-code-review`. Kho Alibaba là nguồn upstream mà fork này đồng bộ từ đó; đây không phải là nơi nhận đóng góp.

[English Version](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## Trước khi bắt đầu

Fork này không phải là một kênh đóng góp mở với một đội ngũ người duy trì. Quyền ghi chỉ dành cho những người được chủ sở hữu cấp quyền, và chủ sở hữu xem xét và hợp nhất các thay đổi. Nếu bạn không có quyền nhưng muốn báo cáo vấn đề hoặc đề xuất thay đổi, hãy dùng issue nếu kho lưu trữ này có bật issue, hoặc liên hệ với chủ sở hữu qua một kênh mà hai bên đã có. Không mở báo cáo ở upstream: những người duy trì Alibaba không theo dõi vấn đề của fork này.

Việc đọc, clone hoặc tải từ kho upstream là không sao. Việc đẩy branch, issue hoặc pull request lên đó không thuộc quy trình này.

## Quy tắc ứng xử

Tham gia đòi hỏi một môi trường tôn trọng, không quấy rối. Hãy phê bình mã, không phê bình con người. Xem [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md).

## Thiết lập phát triển

### Yêu cầu tiên quyết

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) trên Unix; trên Windows, dùng trực tiếp các lệnh `go` khi không có Make.

Trang web trong `pages/` còn cần Node.js 24 LTS và npm. Bản thân CLI không cần Node.js trừ khi bạn dùng phần phụ trợ mô hình Pi tùy chọn.

### Lấy mã nguồn

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` tạo `dist/opencodereview` (`dist/opencodereview.exe` trên Windows). Fork không phát hành gói npm, nên đừng cài gói npm của upstream khi bạn cần kiểm thử bản checkout của mình.

### Kết thúc dòng

Kho lưu trữ áp đặt kết thúc dòng LF. Hãy cấu hình Git chuẩn hóa khi commit:

```bash
git config core.autocrlf input
```

Nếu một thay đổi đưa vào CRLF, hãy chạy `git add --renormalize .` và commit kết quả.

## Phát triển hàng ngày

### Tạo branch

Bắt đầu mọi thay đổi từ `main` của fork, không phải từ upstream:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

Đẩy branch công việc lên `origin` và mở pull request có base là `oOSomnus/open-code-review:main`.

Các tiền tố mô tả loại thay đổi và là quy ước, không phải cổng CI:

| Tiền tố     | Mục đích                              |
| ----------- | ------------------------------------- |
| `feat/`     | Tính năng mới                         |
| `fix/`      | Sửa lỗi                               |
| `docs/`     | Chỉ tài liệu                          |
| `refactor/` | Tái cấu trúc mã (không đổi hành vi)   |
| `test/`     | Thêm hoặc cập nhật kiểm thử           |
| `chore/`    | Thay đổi build, CI hoặc công cụ       |

### Thông điệp commit

Viết thông điệp commit bằng tiếng Anh. Khuyến nghị dùng dạng [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <short summary>

[optional body]
```

Ví dụ:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` kiểm tra tiêu đề pull request và mọi thông điệp commit, bao gồm cả phần thân. Không đưa vào `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]` hoặc một dòng `skip-checks: true`. Hãy sửa lỗi bằng cách chỉnh sửa tiêu đề hoặc viết lại các commit liên quan; một commit sạch sau đó không xóa được vi phạm trước đó. Phần mô tả pull request không bị kiểm tra.

### Kiểm tra

Chạy các kiểm tra phù hợp với thay đổi. Với mã Go:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage` áp đặt ngưỡng độ phủ tổng 90% mà CI sử dụng. Với trang web, từ `pages/`:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Các thay đổi chỉ về tài liệu không chạy job CI Go, vì `ci.yml` bỏ qua các đường dẫn Markdown. GitHub vẫn chạy các workflow khác khi đường dẫn kích hoạt của chúng khớp, bao gồm kiểm tra bản dịch và liên kết. Hãy chạy các kiểm tra cục bộ liên quan được liệt kê bên dưới trước khi yêu cầu review.

### Tiêu đề giấy phép

Mọi tệp nguồn (`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`) cần có tiêu đề SPDX. Sau khi tạo tệp, chạy:

```bash
make license-add
```

### Phong cách mã

- `make check` định dạng và dọn dẹp tại chỗ; đừng chạy các công cụ định dạng riêng trước đó.
- Các tệp nguồn được viết bằng tiếng Anh. `make english-check` từ chối các ký tự phi ASCII bên ngoài các dấu miễn trừ đã được ghi chú.
- Chạy `go generate ./internal/llm` sau khi thay đổi các preset provider trong `internal/llm/providers.go`, và commit cả hai tệp được tạo.
- Chỉ bình luận về các ràng buộc mà mã không thể diễn đạt. Không tường thuật thay đổi, trích dẫn số issue upstream, hoặc để lại chỗ giữ chỗ.

### Kiểm thử

Thêm kiểm thử cho các thay đổi hành vi. Một bản sửa lỗi cần một kiểm thử thất bại trước khi sửa và vượt qua sau khi sửa. Chạy `make test` thay vì `go test` trực tiếp để `LC_ALL=C` được đặt.

## Giữ fork đồng bộ với upstream

Các bước này là thao tác của người duy trì. Chúng đọc từ upstream và chỉ ghi vào fork này.

### Đồng bộ toàn bộ

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

Chỉ chạy dòng `git remote add` khi chưa có remote `upstream`. Nếu đã có remote `upstream` nhưng trỏ đến nơi khác kho Alibaba, hãy dừng lại và sửa một cách có chủ đích; đừng ghi đè remote một cách mù quáng.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

Nếu `git merge-base --is-ancestor upstream/main HEAD` thành công, fork đã chứa `main` của upstream; đừng mở một pull request rỗng. Nếu không, hãy merge và giải quyết xung đột bằng tay:

```bash
git merge --no-ff upstream/main
```

Giữ các hành vi và điểm vào đặc thù của fork, và nhận các bản sửa từ upstream vẫn còn áp dụng được. Nếu không thể giải quyết merge một cách an toàn, hãy chạy `git merge --abort` thay vì đẩy một kết quả dở dang. Ghi lại commit upstream, các quyết định xung đột và việc kiểm tra trong pull request.

Một pull request chứa các commit merge từ upstream phải được merge với quan hệ tổ tiên còn nguyên vẹn. Đừng squash hay rebase nó, nếu không lần đồng bộ tiếp theo sẽ lại trình bày đúng những commit upstream đó. Nếu kho lưu trữ chỉ cho phép merge squash hoặc rebase, hãy để pull request đồng bộ cho chủ sở hữu merge theo cách giữ nguyên quan hệ tổ tiên; đừng đẩy trực tiếp lên `main`.

### Chuyển một tính năng

Dùng một branch chủ đề riêng và cherry-pick các commit triển khai tính năng:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

Chọn commit theo thứ tự phụ thuộc và không đoán commit cha chính của một merge commit. Nếu không xác định được các phụ thuộc hoặc liệu một thay đổi đã có sẵn hay chưa, hãy dừng lại và lần theo nó qua `git log` và diff upstream trước. Giữ dòng `-x` để commit nguồn được ghi lại. Giải quyết xung đột như trên, dùng `git cherry-pick --abort` khi không thể giải quyết an toàn.

Chỉ đẩy branch chủ đề, không bao giờ đẩy upstream hoặc các tag của nó:

```bash
git push --no-follow-tags -u origin HEAD
```

Đừng viết lại `main` đã công bố của fork.

## Tài liệu

### Tệp và bản dịch

| Nhóm tệp | Mục đích |
| --- | --- |
| `README.md` và `docs/i18n/README.*.md` | Điểm vào ngắn gọn và chín bản dịch của nó |
| `CONTRIBUTING.md` và `docs/i18n/CONTRIBUTING.*.md` | Hướng dẫn này và tám bản dịch của nó |
| `pages/src/content/docs/<locale>/` | Trang tài liệu: tiếng Anh cùng `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi` và `id` dùng tiếng Anh dự phòng |
| `pages/src/i18n/<locale>.ts` | Chuỗi giao diện trang web, bao gồm các nhãn đã dịch |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | Hướng dẫn tích hợp mô tả hành vi được phát hành |

Tất cả bản dịch README phải giữ cấu trúc tiêu đề giống `README.md`; kiểm tra chặn `readmes` so sánh dàn ý tiêu đề. Giữ nguyên các khối mã, lệnh, đường dẫn và đích liên kết giữa các ngôn ngữ; chỉ dịch phần văn xuôi. Các trang tài liệu trên site nên giữ ID neo tiếng Anh với cú pháp `{#id}` khi văn bản tiêu đề được dịch.

### Khi nào cập nhật tài liệu

| Thay đổi | Cập nhật |
| --- | --- |
| Quy trình fork, chính sách đóng góp hoặc cấu hình kho lưu trữ | Hướng dẫn này, tám bản dịch của nó và trang `contributing` của site |
| Cài đặt, đường dẫn chạy lần đầu hoặc README gốc | `README.md`, chín bản dịch của nó và các trang site bị ảnh hưởng trong `pages/src/content/docs/` |
| Lệnh CLI, flag, khóa cấu hình hoặc đầu ra | Các chủ đề site mô tả nó (`cli-reference`, `configuration`, `quickstart`, `faq` và các trang tích hợp) và mọi ví dụ sử dụng nó |
| Đồng bộ upstream chạm đến liên kết phân phối hoặc hỗ trợ | Kiểm tra lại từng URL: chỉ giữ liên kết Alibaba ở nơi nó có nghĩa là nguồn upstream, bản phát hành upstream hoặc lịch sử upstream, và không bao giờ dùng nó làm kênh cài đặt hay hỗ trợ của fork này |

Các kênh phân phối upstream vẫn còn. npm, Homebrew, các script cài đặt upstream, Action tái sử dụng của upstream và các tiện ích trình soạn thảo đã phát hành cài đặt bản dựng của Alibaba, không phải fork này. Hãy mô tả chúng như lựa chọn upstream và không trình bày chúng như cách để có binary của fork.

## Gửi pull request

1. Giữ một thay đổi logic cho mỗi pull request.
2. Giải thích đã thay đổi gì và vì sao, và cập nhật mô tả nếu phạm vi thay đổi.
3. Chạy các kiểm tra bao phủ thay đổi.
4. Liên kết các issue liên quan khi chúng tồn tại.
5. Điền mẫu pull request, bao gồm khai báo AI khi AI hỗ trợ công việc.

Dùng tiêu đề theo cùng dạng Conventional Commits như thông điệp commit:

```
feat(viewer): add session search
```

Chủ sở hữu xem xét pull request trong kho lưu trữ này. Không có thời hạn review được đảm bảo, và không có đội ngũ người duy trì riêng để báo cáo lên.

## Phát triển có sự hỗ trợ của AI

Được phép dùng AI hoặc các công cụ LLM. Đầu ra của mô hình chưa được xem xét thì không. Nếu AI có tham gia, hãy tuân theo các quy tắc sau:

1. Khai báo trong issue hoặc pull request ban đầu rằng bạn đã dùng AI/LLM, nêu tên các công cụ hoặc mô hình bạn đã dùng.
2. Hiểu mọi dòng mã mà mô hình đã viết và những gì nó đã thay đổi.
3. Xem xét mọi mã, văn bản và nội dung khác do AI tạo trước khi yêu cầu review.
4. Không gửi các chu kỳ `AI generated -> fixed -> fixed -> fixed` lặp lại; hãy dọn dẹp kết quả trước.
5. Tự trả lời các câu hỏi của người review. AI có thể dịch hoặc trau chuốt câu chữ, nhưng lời giải thích phải là của bạn.
6. Không ghi công commit cho AI/LLM, kể cả qua `Assisted-by`, `Co-developed-by` hoặc các trailer tương tự.
7. Giữ thông điệp commit ngắn; đặt ngữ cảnh quan trọng trong mô tả pull request.
8. Nếu bạn không thể tuân theo các quy tắc này, đừng gửi thay đổi.

## Giấy phép

Bằng việc đóng góp, bạn đồng ý rằng các đóng góp của bạn được cấp phép theo [Apache License 2.0](../../LICENSE).
