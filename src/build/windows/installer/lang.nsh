; Chuỗi giao diện bộ cài theo ngôn ngữ (Tiếng Việt / English).
; File này PHẢI lưu UTF-8 có BOM để makensis đọc đúng dấu tiếng Việt.
; Được include trong project.nsi, sau các dòng !insertmacro MUI_LANGUAGE.

LangString MSG_WIN10 ${LANG_VIETNAMESE} "Phần mềm này chỉ chạy trên Windows 10 (Server 2016) trở lên."
LangString MSG_WIN10 ${LANG_ENGLISH}    "This product is only supported on Windows 10 (Server 2016) and later."

LangString MSG_ARCH ${LANG_VIETNAMESE} "Không thể cài phần mềm này trên kiến trúc Windows hiện tại. Hỗ trợ: ${ARCH}"
LangString MSG_ARCH ${LANG_ENGLISH}    "This product can't be installed on the current Windows architecture. Supports: ${ARCH}"

LangString MSG_WEBVIEW ${LANG_VIETNAMESE} "Đang cài: Microsoft Edge WebView2 Runtime"
LangString MSG_WEBVIEW ${LANG_ENGLISH}    "Installing: Microsoft Edge WebView2 Runtime"

LangString MSG_KEEPDATA ${LANG_VIETNAMESE} "Dữ liệu của bạn (mẫu tem, cơ sở dữ liệu) được giữ lại trong %APPDATA%\bartender-lite."
LangString MSG_KEEPDATA ${LANG_ENGLISH}    "Your data (templates, database) is kept in %APPDATA%\bartender-lite."
