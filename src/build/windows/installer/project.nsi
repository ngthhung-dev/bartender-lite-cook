Unicode true

####
## Please note: Template replacements don't work in this file. They are provided with default defines like
## mentioned underneath.
## If the keyword is not defined, "wails_tools.nsh" will populate them with the values from ProjectInfo.
## If they are defined here, "wails_tools.nsh" will not touch them. This allows to use this project.nsi manually
## from outside of Wails for debugging and development of the installer.
##
## For development first make a wails nsis build to populate the "wails_tools.nsh":
## > wails build --target windows/amd64 --nsis
## Then you can call makensis on this file with specifying the path to your binary:
## For a AMD64 only installer:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\app.exe
## For a ARM64 only installer:
## > makensis -DARG_WAILS_ARM64_BINARY=..\..\bin\app.exe
## For a installer with both architectures:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\app-amd64.exe -DARG_WAILS_ARM64_BINARY=..\..\bin\app-arm64.exe
####
## The following information is taken from the ProjectInfo file, but they can be overwritten here.
####
## !define INFO_PROJECTNAME    "MyProject" # Default "{{.Name}}"
## !define INFO_COMPANYNAME    "MyCompany" # Default "{{.Info.CompanyName}}"
## !define INFO_PRODUCTNAME    "MyProduct" # Default "{{.Info.ProductName}}"
## !define INFO_PRODUCTVERSION "1.0.0"     # Default "{{.Info.ProductVersion}}"
## !define INFO_COPYRIGHT      "Copyright" # Default "{{.Info.Copyright}}"
###
## !define PRODUCT_EXECUTABLE  "Application.exe"      # Default "${INFO_PROJECTNAME}.exe"
## !define UNINST_KEY_NAME     "UninstKeyInRegistry"  # Default "${INFO_COMPANYNAME}${INFO_PRODUCTNAME}"
####
## !define REQUEST_EXECUTION_LEVEL "admin"            # Default "admin"  see also https://nsis.sourceforge.io/Docs/Chapter4.html
####
## Include the wails tools
####
# Thông báo của các macro Wails lấy theo ngôn ngữ đã chọn (xem lang.nsh).
!define WAILS_WIN10_REQUIRED "$(MSG_WIN10)"
!define WAILS_ARCHITECTURE_NOT_SUPPORTED "$(MSG_ARCH)"
!define WAILS_INSTALL_WEBVIEW_DETAILPRINT "$(MSG_WEBVIEW)"

!include "wails_tools.nsh"

# The version information for this two must consist of 4 parts
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# Enable HiDPI support. https://nsis.sourceforge.io/Reference/ManifestDPIAware
ManifestDPIAware true

!include "MUI.nsh"
!include "nsDialogs.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
# !define MUI_WELCOMEFINISHPAGE_BITMAP "resources\leftimage.bmp" #Include this to add a bitmap on the left side of the Welcome Page. Must be a size of 164x314
!define MUI_FINISHPAGE_NOAUTOCLOSE # Wait on the INSTFILES page so the user can take a look into the details of the installation steps
!define MUI_ABORTWARNING # This will warn the user if they exit from the installer.

# Ngôn ngữ bộ cài: chọn ở trang đầu (LanguagePage, xem dưới), mặc định Tiếng Việt.
# Hộp LangDLL của NSIS tự xếp danh sách theo ABC và nút OK/Cancel luôn bằng tiếng
# Anh, nên chỉ còn dùng khi gỡ cài đặt mà không tìm thấy lựa chọn đã lưu.
!define MUI_LANGDLL_WINDOWTITLE "Ngôn ngữ cài đặt / Installer Language / 安装语言 / 설치 언어"
!define MUI_LANGDLL_INFO "Chọn ngôn ngữ cài đặt:$\r$\nPlease select a language:$\r$\n请选择安装语言 / 설치 언어를 선택하세요:"
!define MUI_LANGDLL_ALWAYSSHOW
!define MUI_LANGDLL_REGISTRY_ROOT "HKCU"
!define MUI_LANGDLL_REGISTRY_KEY "Software\bartender-lite"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"

Page custom LanguagePageShow LanguagePageLeave # Chọn ngôn ngữ (Tiếng Việt đầu tiên).
# Chữ trang chào mừng / thư mục / hoàn tất lấy từ lang.nsh ("trợ lý" thay "trợ lí").
!define MUI_WELCOMEPAGE_TITLE "$(MSG_WELCOME_TITLE)"
!define MUI_WELCOMEPAGE_TEXT "$(MSG_WELCOME_TEXT)"
!insertmacro MUI_PAGE_WELCOME # Welcome to the installer page.
# !insertmacro MUI_PAGE_LICENSE "resources\eula.txt" # Adds a EULA page to the installer
!define MUI_DIRECTORYPAGE_TEXT_TOP "$(MSG_DIR_TEXT)"
!insertmacro MUI_PAGE_DIRECTORY # In which folder install page.
!insertmacro MUI_PAGE_INSTFILES # Installing page.
# Trang cuối: ô "Mở Bartender Lite" (đánh dấu sẵn).
!define MUI_FINISHPAGE_TEXT "$(MSG_FINISH_TEXT)"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "$(MSG_RUNAPP)"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchApp
!insertmacro MUI_PAGE_FINISH # Finished installation page.

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES # Uinstalling page

# Ngôn ngữ đầu tiên là mặc định.
!insertmacro MUI_LANGUAGE "Vietnamese"
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "Korean"
!insertmacro MUI_RESERVEFILE_LANGDLL

!include "lang.nsh"

## The following two statements can be used to sign the installer and the uninstaller. The path to the binaries are provided in %1
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

# Tên shortcut ở Desktop và Start Menu (theo yêu cầu người dùng 07/12/2026).
!define SHORTCUT_NAME "Bartender Lite"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe" # Name of the installer's file.
!ifdef WAILS_INSTALL_SCOPE
  !if "${WAILS_INSTALL_SCOPE}" == "user"
    InstallDir "$LOCALAPPDATA\Programs\bartender-lite"
  !else
    InstallDir "$PROGRAMFILES64\bartender-lite"
  !endif
!else
  InstallDir "$PROGRAMFILES64\bartender-lite"
!endif # Default installing folder ($PROGRAMFILES is Program Files folder).
ShowInstDetails show # This will always show the installation details.

Var LangChosen
Var LangDialog
Var LangVI
Var LangEN
Var LangZH
Var LangKO

Function .onInit
   ; NSIS áp ngôn ngữ một lần, ngay sau .onInit. Chọn ngôn ngữ khác ở trang đầu
   ; thì bộ cài tự mở lại với /LANG=<mã> (xem LanguagePageLeave).
   StrCpy $LANGUAGE ${LANG_VIETNAMESE}
   StrCpy $LangChosen 0
   ${GetParameters} $R0
   ClearErrors
   ${GetOptions} $R0 "/LANG=" $R1
   ${IfNot} ${Errors}
   ${AndIf} $R1 != ""
      StrCpy $LANGUAGE $R1
      StrCpy $LangChosen 1
   ${EndIf}
   !insertmacro wails.checkArchitecture
FunctionEnd

Function LanguagePageShow
   ${If} $LangChosen == 1
      Abort ; ngôn ngữ đã chọn (bộ cài được mở lại), bỏ qua trang này
   ${EndIf}
   !insertmacro MUI_HEADER_TEXT "Ngôn ngữ cài đặt" "Chọn ngôn ngữ cho bộ cài và ứng dụng Bartender Lite."
   nsDialogs::Create 1018
   Pop $LangDialog
   ${If} $LangDialog == error
      Abort
   ${EndIf}
   ${NSD_CreateLabel} 0 0 100% 24u "Chọn ngôn ngữ cài đặt / Select a language / 选择安装语言 / 설치 언어 선택:"
   Pop $0
   ${NSD_CreateRadioButton} 10u 30u 90% 12u "Tiếng Việt"
   Pop $LangVI
   ${NSD_AddStyle} $LangVI ${WS_GROUP}
   ${NSD_CreateRadioButton} 10u 46u 90% 12u "English"
   Pop $LangEN
   ${NSD_CreateRadioButton} 10u 62u 90% 12u "简体中文"
   Pop $LangZH
   ${NSD_CreateRadioButton} 10u 78u 90% 12u "한국어"
   Pop $LangKO
   ${NSD_Check} $LangVI
   ${NSD_SetFocus} $LangVI
   nsDialogs::Show
FunctionEnd

Function LanguagePageLeave
   StrCpy $R0 ${LANG_VIETNAMESE}
   ${NSD_GetState} $LangEN $0
   ${If} $0 == ${BST_CHECKED}
      StrCpy $R0 ${LANG_ENGLISH}
   ${EndIf}
   ${NSD_GetState} $LangZH $0
   ${If} $0 == ${BST_CHECKED}
      StrCpy $R0 ${LANG_SIMPCHINESE}
   ${EndIf}
   ${NSD_GetState} $LangKO $0
   ${If} $0 == ${BST_CHECKED}
      StrCpy $R0 ${LANG_KOREAN}
   ${EndIf}
   ${If} $R0 == ${LANG_VIETNAMESE}
      Return ; tiếp tục bằng Tiếng Việt
   ${EndIf}
   ; Mở lại bộ cài bằng ngôn ngữ đã chọn (đang chạy quyền admin nên không hỏi UAC lần nữa).
   ${GetParameters} $R1
   HideWindow
   Exec '"$EXEPATH" $R1 /LANG=$R0'
   Quit
FunctionEnd

; Mở app bằng quyền người dùng thường (qua Explorer), không chạy kèm quyền admin
; của bộ cài.
Function LaunchApp
   Exec '"$WINDIR\explorer.exe" "$INSTDIR\${PRODUCT_EXECUTABLE}"'
FunctionEnd

Function un.onInit
   !insertmacro MUI_UNGETLANGUAGE
FunctionEnd

Section
    !insertmacro wails.setShellContext

    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR

    ; The app starts in the language chosen here (1066 = Vietnamese).
    WriteRegStr HKCU "Software\bartender-lite" "InstallerLanguage" "$LANGUAGE"

    !insertmacro wails.files

    CreateShortcut "$SMPROGRAMS\${SHORTCUT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${SHORTCUT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    !insertmacro wails.writeUninstaller
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    # User data stays in %APPDATA%\bartender-lite. Do not delete it during uninstall.

    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${SHORTCUT_NAME}.lnk"
    Delete "$DESKTOP\${SHORTCUT_NAME}.lnk"

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    !insertmacro wails.deleteUninstaller

    DeleteRegValue HKCU "Software\bartender-lite" "InstallerLanguage"
    DeleteRegKey /ifempty HKCU "Software\bartender-lite"
    DetailPrint "$(MSG_KEEPDATA)"
SectionEnd
