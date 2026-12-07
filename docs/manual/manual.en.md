# Bartender Lite — User Manual

App version: 1.0.14 · Language: English · [Tiếng Việt](manual.vi.md) · [简体中文](manual.zh.md) · [한국어](manual.ko.md)

Bartender Lite designs and prints labels on label printers (Zebra, TSC, Xprinter, Gprinter…).
You design a label on screen, link data from Excel/CSV/SQL, print one label or a whole batch,
and can let the app print automatically when new data arrives.

## Contents

1. [Installation](#1-installation)
2. [Main window](#2-main-window)
3. [Title bar: theme and language](#3-title-bar-theme-and-language)
4. [Toolbar](#4-toolbar)
5. [Creating a label and label properties](#5-creating-a-label-and-label-properties)
6. [Adding objects](#6-adding-objects)
7. [Selecting and editing objects](#7-selecting-and-editing-objects)
8. [Barcodes and QR codes](#8-barcodes-and-qr-codes)
9. [Layers panel](#9-layers-panel)
10. [Data source and data fields](#10-data-source-and-data-fields)
11. [Automations](#11-automations)
12. [Importing printer code (ZPL / TSPL / EPL)](#12-importing-printer-code-zpl--tspl--epl)
13. [Export](#13-export)
14. [Preview](#14-preview)
15. [Print](#15-print)
16. [App settings](#16-app-settings)
17. [Printer settings](#17-printer-settings)
18. [Document information](#18-document-information)
19. [Help, shortcuts and troubleshooting](#19-help-shortcuts-and-troubleshooting)

---

## 1. Installation

1. Download `bartender-lite-<version>-win-x64-setup.exe` from the
   [Releases](https://github.com/ngthhung-dev/bartender-lite-cook/releases) page and run it.
2. **Choose a language**: the first page lists Tiếng Việt (preselected), English, 简体中文, 한국어.
   Pick another language and click **Next**; the installer reopens in that language.
   This language is also the app's language on first start.
3. Click **Next** on the welcome page, choose the install folder (default `C:\Program Files\bartender-lite`),
   then click **Install**. If Microsoft Edge WebView2 is missing, the installer adds it.
4. On the last page keep **Open Bartender Lite** ticked and click **Finish** to start the app.

The installer creates **Bartender Lite** shortcuts on the Desktop and in the Start menu. Uninstalling keeps
your data (templates, database) in `%APPDATA%\bartender-lite`.

## 2. Main window

![Main window](images/en/01-main.png)

From top to bottom:

| Area | What it does |
|---|---|
| **Title bar** | Name of the open label (`*` = unsaved), light/dark theme button, language, minimize / maximize / close. |
| **Toolbar** | New, open, save; editing; show/hide panels; import/export; data source; automations; preview; print; settings; help. |
| **Context bar** | Changes with the selected object. With nothing selected: rulers, grid, snap, zoom. |
| **Left panel** | Top: **Objects** (add text, barcodes, shapes…). Bottom: **Label properties**. Drag the divider to resize the two parts. |
| **Canvas** | The label being designed, with millimetre rulers. |
| **Right panel — Layers** | All objects in stacking order. |
| **Status bar** | Label size, resolution, X/Y/W/H of the selected object, version. |

Drag the inner edge of the left/right panel to change its width; double-click that edge to reset it.
Panel sizes are remembered.

## 3. Title bar: theme and language

![Language menu in the title bar](images/en/02-titlebar.png)

- The **sun / moon / monitor** button cycles the theme: Light → Dark → System.
- The **language** button (e.g. `EN`) opens a menu: Tiếng Việt, English, 简体中文, 한국어.
  The interface changes at once, no restart needed.
- Drag the title bar to move the window; double-click it to maximize / restore.

Dark theme:

![Dark theme](images/en/21-main-dark.png)

## 4. Toolbar

![Toolbar](images/en/03-toolbar.png)

Buttons follow the order of the work:

| Group | Buttons | What they do |
|---|---|---|
| File | **New**, **Open**, **Save**, **Save as** | Blank label, open an `.sld` template, save, save to a new file. |
| Edit | Undo, Redo, Cut, Copy, Paste, Duplicate, Delete | Act on the selected objects. |
| View | Show/hide left panel, Show/hide right panel | Give the canvas more room. |
| Exchange | **Import**, **Export ▾** | Import printer code; export template, PNG/JPEG image, PDF. |
| Data | **Data source**, **Automations** | Load data for batch printing; print automatically from a folder or SQL. |
| Output | **Preview**, **Print** | See the whole page as printed; send to the printer. |
| App | ⚙ Settings, ? Help | App and printer settings; quick help (F1). |

## 5. Creating a label and label properties

1. Click **New** (Ctrl+N). If the open label has unsaved changes, the app asks whether to save first.
2. In **Label properties** (bottom left) set:
   - the label **Name**;
   - a **Preset** size (2×3, 4×6, A4, A5… or **Custom**), **Width/Height (mm)**;
   - **Resolution** (203 / 300 / 600 dpi — match the printer);
   - **Layout**: **Orientation** (portrait/landscape), **Paper** (labels only or several labels per sheet, with margins, rows/columns);
   - **Serial numbering** for `{{serial}}`: start, step, digits.
3. Click **Save** (Ctrl+S) to save an `.sld` file.

![Label properties](images/en/07-label-props.png)

While there are unsaved changes the app saves a draft every second. If it closes unexpectedly, the next
start offers **Restore draft**. The draft never overwrites the original `.sld` file.

## 6. Adding objects

![Objects panel](images/en/04-objects.png)

1. In **Objects**, click the type to add:
   - **Text** — one line; **Rich text** — several lines, bold/italic/underline, colour, lists;
   - **Barcode**, **QR Code**;
   - **Image** (PNG, JPEG, GIF, SVG), **Table**;
   - **Shapes**: rectangle, rounded rectangle, ellipse, triangle, diamond, pentagon, hexagon, star, arrow, line.
2. The new object appears on the label, already selected. Drag it into place.
   New text is centred horizontally and vertically by default.

## 7. Selecting and editing objects

### Select and move

- Click an object to select it; **Ctrl+click** adds to the selection; drag on empty space (or **Alt+drag**) to marquee-select.
- Drag to move, drag the 8 square handles to resize, drag the round handle above to rotate.
- Arrow keys nudge 0.5 mm (hold **Shift** = 5 mm).
- **Snap** (context bar) aligns to the 0.5 mm grid, other objects' edges/centres and the label centre.

![Selected object and context bar](images/en/05-select.png)

With an object selected, the **context bar** shows its icon and type (e.g. *Text*, *QR Code*) and quick
controls: font, size, bold/italic, colour, rotation, flip, alignment, layer order, lock, hide.
The status bar shows **X / Y**, **W / H** (mm) and **Layer**.

### Object properties popup

**Double-click** an object (on the label or in Layers) to open **Object properties**:

![Object properties popup](images/en/06-props.png)

- On the left is a **live preview** of just that object.
- On the right are all its properties: name, **Data field**, X/Y, width/height, rotation, content,
  **Max lines**, font, size, bold/italic, alignment, colour…
- Click **Close** when done; changes are applied immediately.

### Text and rich text

- Type the content in the properties, or click the edit button to open the rich-text editor.
- **Max lines** limits the number of lines; overflow ends with "…".
- Fonts can be the bundled Noto Sans or any font installed on the PC.

### Tables

Double-click a table (or **Edit table**) to add/remove rows and columns, set a header row, borders, padding,
alignment and fonts per cell. Cells can contain `{{column}}` to pull data.

## 8. Barcodes and QR codes

![Context bar with a barcode selected](images/en/09-barcode-ctx.png)

1. Add a **Barcode** or **QR Code**, then double-click it to open its properties.
2. Choose the **symbology** (Code 128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, ITF, ITF-14, Codabar,
   QR, Data Matrix, PDF417, Aztec) and enter the **data**, or link `{{column}}`.
3. Turn on **Show text** to print the content under the code; set its **alignment**, **size**, **bold/italic**.
   The text always stays inside the object box; long data wraps.
4. For QR codes choose the **Error correction** level: L (7%), M (15%, default), Q (25%), H (30%).

With **Max lines** set, the barcode/QR keeps the same size whether the data is long or short, and the text
always starts on line 1 right under the code. Invalid data (e.g. a wrong EAN-13 check digit) is shown in red
and in the status bar.

The symbologies listed are chosen in **Settings → General → Barcode symbologies**.

## 9. Layers panel

![Layers panel with several objects selected](images/en/08-layers.png)

- Each row is one object, with a type icon (text, barcode, QR, shape…).
- Click a row to select; **Ctrl/Shift+click** or tick the checkbox to select several.
- **Drag** rows to change the stacking order.
- Eye icon: **show/hide**; padlock: **lock** (cannot be moved by accident).
- Select several objects and click **Group** to group them; double-click a group name to rename it.

## 10. Data source and data fields

Use **Data source** to print a batch from a list, like mail merge in Word.

![Data source dialog](images/en/12-data.png)

1. Click **Data source** in the toolbar.
2. Load data in one of these ways:
   - **Import CSV / JSON / Excel** — `.csv`, `.tsv`, `.json`, `.xlsx`, `.xlsm` files;
   - **SQLite (read-only)** — choose a `.db` / `.sqlite` file and enter a `SELECT` query;
   - **SQL Server (read-only)** — server, database, login; connections can be saved
     (password encrypted), TLS encryption on by default.
3. Link columns into the label with `{{column}}` in text, barcodes, QR codes or table cells. For a file with
   columns `item_code`, `item_name`: text `Name: {{item_name}}`, barcode data `{{item_code}}`.
4. Click a row in the data grid to see that row's label on the canvas.

Built-in codes, no column needed:

| Code | Meaning |
|---|---|
| `{{serial}}` | Auto-incrementing number (start/step/digits in **Label properties**). `{{serial:5}}` = 5 digits. |
| `{{date}}`, `{{time}}`, `{{datetime}}` | Date/time at print. Custom format: `{{date:DD/MM/YYYY}}`, `{{time:HH:mm}}`. |

**Integration API** lets other software (ERP, MES, scripts) send print jobs over this PC's local network
interface. It is off by default; turn it on in **Settings** when needed.

## 11. Automations

Automations **print without anyone clicking Print**. The app must be running.

### Create an automation

![Automations dialog](images/en/13-automations.png)

1. Click **Automations** in the toolbar.
2. Click **New automation** and fill in:
   - **Name**; **Type**: **Watch folder** or **Scheduled SQL query**;
   - **Enabled (run on schedule)** — new automations start enabled;
   - **Template name** (empty = the open template), **Printer**, **Interval (seconds)** (minimum 5);
   - an optional printer address override;
   - Watch folder: **Watched folder**, e.g. `D:\ToPrint`;
   - SQL query: a SQL Server connection saved in **Data source** and the query.
3. Click **Create automation**. The new row shows **Running** (green).

How it works:

- **Watch folder**: on every interval the app checks the folder; each new `.csv/.tsv/.json/.xlsx/.xlsm` file
  is printed (all rows) and moved to `processed/` (or `error/` on failure). Each file prints once.
  Excel lock files (`~$…`) are skipped.
- **Scheduled SQL query**: the first run prints every row; later runs print **only new rows**.
- Row buttons: ⏻ enable/pause (green = running), ▶ run now, 🗑 delete.
- The small line under the name shows type, state and the last run's result
  (e.g. `files=1 records=20`, or an error message).

### Working with several automations

![Editing several automations at once](images/en/14-automation-bulk.png)

1. Tick the rows to work on (or **Select all** at the top).
2. An action bar appears: **Edit**, **Enable**, **Pause**, **Run now**, **Duplicate**, **Delete**
   (click Delete twice to confirm).
3. **Edit selected**: only the fields you fill in change (state, template, printer, interval, address);
   empty fields keep each automation's own value. Click **Apply to N automations**.
4. **Drag** rows to reorder; dragging a ticked row moves the whole ticked group.

Note: two automations must not watch the same folder. Duplicates are created paused to avoid this.

## 12. Importing printer code (ZPL / TSPL / EPL)

![Import dialog](images/en/10-import.png)

1. Click **Import** in the toolbar.
2. Paste the code (e.g. `^XA^FO50,50^A0N,30,30^FDHello^FS^XZ`) or click **Choose file…** to open a
   `.zpl` / `.tspl` / `.txt` file.
3. Keep **Auto-detect** or choose the format, then click **Import**.

The app creates text, barcode, QR, box… objects you can keep editing. Commands that cannot be converted
(e.g. raster graphics) are listed as warnings.

## 13. Export

![Export menu](images/en/11-export.png)

| Item | File | Use it for |
|---|---|---|
| **Template** | `.sld` | The app's own file: move to another PC, send to someone to edit. |
| **Image** | `.png` | Sharp image on white: chat apps, documents. |
| **Image** | `.jpg` | Smaller than PNG. |
| **Document** | `.pdf` | Print shops, office printers, records. |

Images and PDF use the **currently selected data record** in Data source.

## 14. Preview

![Page preview](images/en/15-preview.png)

Click **Preview** to see **the whole page exactly as printed**: paper size, margins, several labels per sheet.
With data loaded, use **◀ / ▶** (or the left/right arrow keys) to step through records.
Check it before large print runs to save labels.

## 15. Print

![Print dialog](images/en/16-print.png)

1. Click **Print** (Ctrl+P).
2. Choose the **Printer** (the list comes from **Settings → Printers**). You can change the
   **Connection / address** for this job.
3. Set **Copies**. With data loaded, choose the current record or all records.
4. Click **Print**.

- If the same content was printed before, the app asks again (**Print anyway**) to avoid duplicate asset/serial numbers.
- During a batch, **Cancel remaining** stops before the next label; labels already sent cannot be recalled.
- Labels with Vietnamese, Chinese or Korean text: use the printer's **raster** mode to print exactly as on screen.

## 16. App settings

![Settings — General tab](images/en/17-settings.png)

Click ⚙ in the toolbar. The **General** tab has:

- **Default printer**: preselected in the Print dialog.
- **Barcode symbologies**: which types appear in the barcode list (common ones on by default).
- **Integration API**: allow other software to send print jobs, or not.
- **Print history**: recent print jobs, with a clear button.
- **About**: version and data location.

## 17. Printer settings

![Settings — Printers tab](images/en/18-printers.png)

In **Settings**, open the **Printers** tab:

1. Pick a printer in the list on the left. **Drag** to reorder the list.
2. Edit its details on the right:
   - **Display name**, paper width/height (mm), **Resolution** (203/300 dpi);
   - **Mode**: **native commands** (ZPL/TSPL — fast, depends on printer fonts) or **raster**
     (sends an image — prints exactly as on screen; use it for Vietnamese/Chinese/Korean);
   - **Darkness**, **Speed**;
   - **Connection / address**: network printer `192.168.1.50:9100`; USB printer on Windows
     `spool:Printer name` (exactly as in *Printers & scanners*); test file `file:C:\test.zpl`;
   - **Calibration**: **X/Y offset (mm)** when prints are shifted consistently; **Media sensor**: gap,
     black mark or continuous.
3. Click **Save**. **Test connection** checks that a network printer answers; **Set as default** makes it the
   default printer.
4. **Delete** (click twice) removes a printer you don't use; **Restore deleted printers** brings them back.

## 18. Document information

![Document information](images/en/20-docinfo.png)

Click the ⓘ icon next to **Label** in Label properties (or **Ctrl+I**) to store a description, author,
company, department, tags, revision, notes and custom fields in the `.sld` file.
This information is not printed unless you add it to the label as text.

## 19. Help, shortcuts and troubleshooting

![Quick help](images/en/19-help.png)

Click **?** in the toolbar or press **F1** to open the in-app quick help.

### Keyboard shortcuts

| Keys | Action |
|---|---|
| `Ctrl+N` / `Ctrl+O` | New label / Open |
| `Ctrl+S` / `Ctrl+Shift+S` | Save / Save as |
| `Ctrl+Z` / `Ctrl+Shift+Z` | Undo / Redo |
| `Ctrl+C` / `Ctrl+X` / `Ctrl+V` | Copy / Cut / Paste |
| `Ctrl+D` | Duplicate |
| `Ctrl+A` | Select all |
| `Ctrl+P` | Print |
| `Ctrl+I` | Document information |
| `Ctrl+0` | Fit to window |
| `Ctrl++` / `Ctrl+-` | Zoom in / out |
| Arrow keys | Nudge 0.5 mm (Shift = 5 mm) |
| `Delete` | Delete object |
| `F1` | Help |
| `Esc` | Close dialog / clear selection |

### Troubleshooting

- **Wrong characters when printing**: switch the printer to **raster** mode.
- **Prints shifted consistently**: **Settings → Printers → Calibration**, adjust X/Y offset in 0.5 mm steps.
  Printer feeds extra labels: check the media sensor type and the gap.
- **Network printer does not print**: click **Test connection**; make sure port 9100 is open and not blocked by a firewall.
- **Automation does not run**: its state must be **Running**; check the folder path, template name and the
  message line under the automation name.
- **App closed unexpectedly**: on the next start choose **Restore draft**.
- App data lives in `%APPDATA%\bartender-lite` (database `bartender-lite.db`, draft `draft.json`).

---

Bartender Lite by ngthhung — Copyright © 2026 ngthhung · ngthhung.dev@gmail.com · 0968 799 365
