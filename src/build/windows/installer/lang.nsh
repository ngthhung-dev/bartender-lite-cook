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
