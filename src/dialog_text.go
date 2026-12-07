package main

// dialogText holds the Simplified Chinese and Korean text of native dialog
// titles and file filters, keyed by the English text passed to App.tr.
var dialogText = map[string][2]string{
	"Untitled":                         {"未命名", "제목 없음"},
	"Open label template":              {"打开标签模板", "라벨 템플릿 열기"},
	"Bartender Lite template (*.sld)":  {"Bartender Lite 模板 (*.sld)", "Bartender Lite 템플릿 (*.sld)"},
	"Export label template":            {"导出标签模板", "라벨 템플릿 내보내기"},
	"PNG image (*.png)":                {"PNG 图片 (*.png)", "PNG 이미지 (*.png)"},
	"JPEG image (*.jpg)":               {"JPEG 图片 (*.jpg)", "JPEG 이미지 (*.jpg)"},
	"PDF document (*.pdf)":             {"PDF 文档 (*.pdf)", "PDF 문서 (*.pdf)"},
	"Export label":                     {"导出标签", "라벨 내보내기"},
	"Insert image":                     {"插入图片", "이미지 삽입"},
	"Images (*.png, *.jpg, *.jpeg, *.gif, *.svg)": {"图片 (*.png, *.jpg, *.jpeg, *.gif, *.svg)", "이미지 (*.png, *.jpg, *.jpeg, *.gif, *.svg)"},
	"Import printer code":              {"导入打印机代码", "프린터 코드 가져오기"},
	"Printer code (*.zpl, *.epl, *.tspl, *.txt)": {"打印机代码 (*.zpl, *.epl, *.tspl, *.txt)", "프린터 코드 (*.zpl, *.epl, *.tspl, *.txt)"},
	"Save label template as":           {"标签模板另存为", "라벨 템플릿 다른 이름으로 저장"},
	"Import label data":                {"导入标签数据", "라벨 데이터 가져오기"},
	"Data files (*.csv, *.tsv, *.json, *.xlsx, *.xlsm)": {"数据文件 (*.csv, *.tsv, *.json, *.xlsx, *.xlsm)", "데이터 파일 (*.csv, *.tsv, *.json, *.xlsx, *.xlsm)"},
	"Open SQLite database":             {"打开 SQLite 数据库", "SQLite 데이터베이스 열기"},
}
