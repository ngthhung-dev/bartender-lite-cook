; Chuỗi giao diện bộ cài theo ngôn ngữ (Tiếng Việt / English / 简体中文 / 한국어).
; File này PHẢI lưu UTF-8 có BOM để makensis đọc đúng dấu tiếng Việt.
; Được include trong project.nsi, sau các dòng !insertmacro MUI_LANGUAGE.

LangString MSG_WIN10 ${LANG_VIETNAMESE} "Phần mềm này chỉ chạy trên Windows 10 (Server 2016) trở lên."
LangString MSG_WIN10 ${LANG_ENGLISH}    "This product is only supported on Windows 10 (Server 2016) and later."
LangString MSG_WIN10 ${LANG_SIMPCHINESE} "本软件仅支持 Windows 10 (Server 2016) 及以上版本。"
LangString MSG_WIN10 ${LANG_KOREAN}     "이 프로그램은 Windows 10 (Server 2016) 이상에서만 지원됩니다."

LangString MSG_ARCH ${LANG_VIETNAMESE} "Không thể cài phần mềm này trên kiến trúc Windows hiện tại. Hỗ trợ: ${ARCH}"
LangString MSG_ARCH ${LANG_ENGLISH}    "This product can't be installed on the current Windows architecture. Supports: ${ARCH}"
LangString MSG_ARCH ${LANG_SIMPCHINESE} "无法在当前 Windows 架构上安装本软件。支持：${ARCH}"
LangString MSG_ARCH ${LANG_KOREAN}     "현재 Windows 아키텍처에는 이 프로그램을 설치할 수 없습니다. 지원: ${ARCH}"

LangString MSG_WEBVIEW ${LANG_VIETNAMESE} "Đang cài: Microsoft Edge WebView2 Runtime"
LangString MSG_WEBVIEW ${LANG_ENGLISH}    "Installing: Microsoft Edge WebView2 Runtime"
LangString MSG_WEBVIEW ${LANG_SIMPCHINESE} "正在安装：Microsoft Edge WebView2 Runtime"
LangString MSG_WEBVIEW ${LANG_KOREAN}     "설치 중: Microsoft Edge WebView2 Runtime"

LangString MSG_KEEPDATA ${LANG_VIETNAMESE} "Dữ liệu của bạn (mẫu tem, cơ sở dữ liệu) được giữ lại trong %APPDATA%\bartender-lite."
LangString MSG_KEEPDATA ${LANG_ENGLISH}    "Your data (templates, database) is kept in %APPDATA%\bartender-lite."
LangString MSG_KEEPDATA ${LANG_SIMPCHINESE} "你的数据（模板、数据库）保留在 %APPDATA%\bartender-lite。"
LangString MSG_KEEPDATA ${LANG_KOREAN}     "데이터(템플릿, 데이터베이스)는 %APPDATA%\bartender-lite에 보관됩니다."

LangString MSG_RUNAPP ${LANG_VIETNAMESE} "Mở Bartender Lite"
LangString MSG_RUNAPP ${LANG_ENGLISH}    "Open Bartender Lite"
LangString MSG_RUNAPP ${LANG_SIMPCHINESE} "打开 Bartender Lite"
LangString MSG_RUNAPP ${LANG_KOREAN}     "Bartender Lite 열기"

; Chữ trên các trang của bộ cài. Bản tiếng Việt có sẵn của NSIS viết "trợ lí";
; dùng "trợ lý" theo yêu cầu. Ba ngôn ngữ còn lại giữ nguyên chữ gốc của NSIS.
; Trang chào mừng / hoàn tất: xuống dòng viết \r\n (chữ thường, không phải $\r$\n).
LangString MSG_WELCOME_TITLE ${LANG_VIETNAMESE} "Chào mừng đến với Trợ lý Cài đặt $(^NameDA)"
LangString MSG_WELCOME_TITLE ${LANG_ENGLISH}    "Welcome to $(^NameDA) Setup"
LangString MSG_WELCOME_TITLE ${LANG_SIMPCHINESE} "欢迎使用 $(^NameDA) 安装程序"
LangString MSG_WELCOME_TITLE ${LANG_KOREAN}     "$(^NameDA) 설치를 시작합니다."

LangString MSG_WELCOME_TEXT ${LANG_VIETNAMESE} "Trình trợ lý sẽ hướng dẫn bạn cài đặt $(^NameDA).\r\n\r\nBạn nên đóng tất cả các chương trình khác trước khi bắt đầu cài đặt. Điều này giúp cập nhật các tập tin hệ thống mà không cần khởi động lại máy tính.\r\n\r\n$_CLICK"
LangString MSG_WELCOME_TEXT ${LANG_ENGLISH}    "Setup will guide you through the installation of $(^NameDA).\r\n\r\nIt is recommended that you close all other applications before starting Setup. This will make it possible to update relevant system files without having to reboot your computer.\r\n\r\n$_CLICK"
LangString MSG_WELCOME_TEXT ${LANG_SIMPCHINESE} "此程序将引导你完成 $(^NameDA) 的安装。\r\n\r\n在安装之前，请先关闭其他所有应用程序。这将确保安装程序能够更新所需的系统文件，从而避免在安装后重新启动计算机。\r\n\r\n$_CLICK"
LangString MSG_WELCOME_TEXT ${LANG_KOREAN}     "이 프로그램은 당신의 컴퓨터에 $(^NameDA)(을)를 설치할 것입니다.\r\n\r\n설치를 시작하기 전 가능한 한 모든 프로그램을 종료하여 주시기 바랍니다. 이는 재부팅을 하지 않고서도 시스템 파일을 수정할 수 있게 해줍니다.\r\n\r\n$_CLICK"

LangString MSG_DIR_TEXT ${LANG_VIETNAMESE} "Trình trợ lý sẽ cài đặt $(^NameDA) vào thư mục sau. Để cài đặt vào một thư mục khác, hãy nhấn Duyệt để chọn thư mục. $_CLICK"
LangString MSG_DIR_TEXT ${LANG_ENGLISH}    "Setup will install $(^NameDA) in the following folder. To install in a different folder, click Browse and select another folder. $_CLICK"
LangString MSG_DIR_TEXT ${LANG_SIMPCHINESE} "安装程序将把 $(^NameDA) 安装到以下目录。要安装到另一个目录，请点击 [浏览(B)...] 并选择其他的文件夹。 $_CLICK"
LangString MSG_DIR_TEXT ${LANG_KOREAN}     "$(^NameDA)(을)를 다음 폴더에 설치할 예정입니다. $\r$\n다른 폴더에 설치하고 싶으시면 '찾아보기' 버튼을 눌러서 다른 폴더를 선택해 주세요. $_CLICK"

LangString MSG_FINISH_TEXT ${LANG_VIETNAMESE} "$(^NameDA) đã được cài đặt vào máy tính của bạn.\r\n\r\nNhấn “Hoàn thành” để đóng Trình trợ lý."
LangString MSG_FINISH_TEXT ${LANG_ENGLISH}    "$(^NameDA) has been installed on your computer.\r\n\r\nClick Finish to close Setup."
LangString MSG_FINISH_TEXT ${LANG_SIMPCHINESE} "$(^NameDA) 已经成功安装到本机。\r\n点击 [完成(F)] 关闭安装程序。"
LangString MSG_FINISH_TEXT ${LANG_KOREAN}     "$(^NameDA)의 설치가 완료되었습니다.\r\n\r\n설치 프로그램을 마치려면 '마침' 버튼을 눌러 주세요."
