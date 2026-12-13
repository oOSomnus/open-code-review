# Open Code Review

Đây là bản fork cá nhân của [Open Code Review](https://github.com/alibaba/open-code-review) do [@oOSomnus](https://github.com/oOSomnus) duy trì. Công cụ đọc diff Git, gửi phần mã đã thay đổi tới một mô hình, rồi in nhận xét rà soát kèm số tệp và số dòng. Công cụ cũng rà soát được toàn bộ tệp, có hoặc không có diff.

Kho Alibaba là nguồn thượng nguồn mà fork này đồng bộ về. Đó không phải nguồn của tệp nhị phân trong fork này.

Bản dịch: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | Tiếng Việt | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## Những gì bạn cần

- Quyền truy cập kho này thông qua một bản clone bạn có thể kéo về.
- Git 2.41 trở lên.
- Go 1.26.10 trở lên để build CLI.
- Make trên Unix. Trên Windows, các lệnh `go` bên dưới vẫn dùng được mà không cần Make.
- Khóa API hoặc gói đăng ký của một nhà cung cấp mô hình, hoặc một lần đăng nhập Pi sẵn có.

Node.js và npm không cần để build hoặc chạy CLI với các nhà cung cấp tích hợp sẵn. Backend Pi tùy chọn mới cần chúng.

## Cài đặt

Fork này không phát hành gói npm. Hãy build từ mã nguồn:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` phải nằm trong `PATH` của bạn. Nếu một `ocr` khác xuất hiện trước, các lệnh bên dưới sẽ dùng nó.

Kiểm tra bản build bạn đang chạy:

```bash
ocr --version
```

`ocr --version` in ra phiên bản, commit, nền tảng và ngày build. `ocr version` còn in URL kho thượng nguồn; dòng đó ghi lại xuất xứ của dự án, không cho biết bạn đã cài tệp nhị phân nào.

### Windows

Build tệp thực thi rồi đưa nó vào `PATH`:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Kết nối mô hình

```bash
ocr config provider
ocr config model
```

Lệnh đầu tiên hỏi nhà cung cấp và thông tin xác thực của nhà cung cấp đó. Lệnh thứ hai chọn mô hình. Cả hai lưu vào `~/.opencodereview/config.json`, và quá trình thiết lập sẽ kiểm tra kết nối khi kết thúc.

### Dùng nhà cung cấp Pi (tùy chọn)

Pi là một backend mô hình riêng, có danh mục nhà cung cấp và các lần đăng nhập của riêng nó. OCR chỉ dùng Pi khi bạn chọn một nhà cung cấp Pi.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` cần Node.js 22.19 trở lên và npm. `ocr pi login` lưu thông tin xác thực trong thư mục agent của Pi (`~/.pi/agent`, hoặc thư mục do `PI_CODING_AGENT_DIR` chỉ định), nên một lần đăng nhập Pi sẵn có được tái sử dụng. Chọn ID mô hình từ `ocr pi models`; không dán khóa vào lệnh. Xem [Tài liệu tham chiếu CLI](../../pages/src/content/docs/en/cli-reference.md) để có danh sách đầy đủ các lệnh `ocr pi`.

## Dùng workbench

`ocr tui` mở một workbench tương tác dùng để rà soát, quét mã, xem phiên, xem báo cáo và thiết lập nhà cung cấp:

```bash
ocr tui
```

Lệnh `ocr` trần mở đúng workbench đó khi không có đối số, không có flag, đồng thời đầu vào và đầu ra đều là terminal thật, trừ khi `TERM` là `dumb`. Đầu vào hoặc đầu ra bị chuyển hướng sẽ giữ hành vi cũ và in trợ giúp thay thế. Script nên tiếp tục gọi các lệnh con tường minh như `ocr review` và `ocr scan`; `ocr` trần không phải điểm vào dành cho script.

Trong workbench, dùng các phím mũi tên để di chuyển, Enter để mở, Ctrl+K để tìm kiếm thao tác và `q` để thoát. Màn hình chính liệt kê Review changes, Scan files, Sessions, Reports, Providers & models cùng các công cụ khác.

Để xem một bản rà soát workspace sẽ gồm những tệp nào mà không gọi mô hình:

```bash
ocr review --preview
```

## Rà soát mã

Mở một kho Git và chạy:

```bash
ocr review
```

Lệnh này rà soát các thay đổi đã stage, chưa stage và chưa được theo dõi. Một số dạng phổ biến khác:

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

Để tiếp tục một bản rà soát đã dừng:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Phân phối từ thượng nguồn

Gói npm, công thức Homebrew, các script cài đặt, GitHub Action tái sử dụng và tiện ích mở rộng trình soạn thảo đã phát hành đều cài bản build thượng nguồn của Alibaba, không phải fork này:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Chúng hữu ích khi bạn muốn bản phát hành thượng nguồn. Đừng dùng chúng nếu bạn cần mã của fork này. Trang tài liệu thượng nguồn là <https://open-codereview.ai>.

## Tài liệu

Mã nguồn của trang web nằm trong kho này:

- [Cài đặt](../../pages/src/content/docs/en/installation.md)
- [Bắt đầu nhanh](../../pages/src/content/docs/en/quickstart.md)
- [Cấu hình](../../pages/src/content/docs/en/configuration.md)
- [Tài liệu tham chiếu CLI](../../pages/src/content/docs/en/cli-reference.md)
- [Quy tắc rà soát](../../pages/src/content/docs/en/review-rules.md)
- [Tích hợp](../../pages/src/content/docs/en/integrations/coding-agents.md)
- [Câu hỏi thường gặp](../../pages/src/content/docs/en/faq.md)

Để build trang web cục bộ, xem [pages/README.md](../../pages/README.md). Việc triển khai trang công khai chỉ giới hạn ở kho thượng nguồn; fork này không phát hành trang đó.

## Giấy phép

Apache-2.0. Xem [LICENSE](../../LICENSE).
