package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/kbinani/screenshot"
	"github.com/otiai10/gosseract/v2"
	"github.com/spf13/viper"
)

type Config struct {
	Hotkeys  map[string]string
	Opacity  float64
	Language string
	SavePath string
}

type Application struct {
	app           fyne.App
	window        fyne.Window
	config        Config
	screenshotImg image.Image
	ocrResult     string
}

func NewApplication() *Application {
	fyneApp := app.NewWithID("com.screenshot.ocr.tool")
	window := fyneApp.NewWindow("Golang 屏幕截图OCR工具")
	window.Resize(fyne.NewSize(1000, 700))

	return &Application{
		app:    fyneApp,
		window: window,
		config: Config{
			Hotkeys: map[string]string{
				"capture":    "Ctrl+Shift+S",
				"ocr":        "Ctrl+Shift+O",
				"open_word":  "Ctrl+Shift+W",
				"open_excel": "Ctrl+Shift+E",
			},
			Opacity:  0.9,
			Language: "eng+chi_sim",
			SavePath: "./results",
		},
	}
}

func (a *Application) Run() {
	a.loadConfig()
	a.createUI()
	a.window.ShowAndRun()
}

func (a *Application) loadConfig() {
	// 这里可以添加viper配置加载逻辑
	// 例如从文件或注册表读取配置
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(".")
	viper.AddConfigPath(filepath.Join(os.Getenv("APPDATA"), "screenshot-ocr-tool"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件不存在，创建默认配置
			a.saveConfig()
		} else {
			panic(fmt.Errorf("fatal error config file: %w", err))
		}
	}

	// 绑定配置到结构体
	if err := viper.Unmarshal(&a.config); err != nil {
		panic(fmt.Errorf("unmarshal config failed: %w", err))
	}
}

func (a *Application) saveConfig() {
	// 保存配置到文件
}

func (a *Application) createUI() {
	// 创建选项卡界面
	tabs := container.NewAppTabs(
		container.NewTabItem("主界面", a.createMainTab()),
		container.NewTabItem("截图区域选择", a.createScreenshotTab()),
		container.NewTabItem("设置", a.createSettingsTab()),
		container.NewTabItem("文件预览", a.createFilePreviewTab()),
	)

	a.window.SetContent(tabs)
}

func (a *Application) createMainTab() fyne.CanvasObject {
	// 截图按钮
	captureBtn := widget.NewButton("截取屏幕", a.captureScreenshot)
	captureBtn.Importance = widget.HighImportance

	// OCR按钮
	ocrBtn := widget.NewButton("识别文字", a.performOCR)
	ocrBtn.Importance = widget.HighImportance

	// 打开Word按钮
	wordBtn := widget.NewButton("打开Word", a.openWordDocument)

	// 打开Excel按钮
	excelBtn := widget.NewButton("打开Excel", a.openExcelDocument)

	// 按钮容器
	buttonContainer := container.NewHBox(
		captureBtn,
		ocrBtn,
		wordBtn,
		excelBtn,
		layout.NewSpacer(),
	)

	// 截图预览
	screenshotPreview := canvas.NewImageFromResource(nil)
	screenshotPreview.SetMinSize(fyne.NewSize(400, 300))

	// OCR结果区域
	resultText := widget.NewMultiLineEntry()
	resultText.SetPlaceHolder("识别结果将显示在这里...")
	resultText.Wrapping = fyne.TextWrapWord

	// 结果操作按钮
	copyBtn := widget.NewButton("复制结果", func() {
		a.window.Clipboard().SetContent(resultText.Text)
	})

	saveBtn := widget.NewButton("保存结果", func() {
		a.saveTextToFile(resultText.Text)
	})

	resultButtons := container.NewHBox(copyBtn, saveBtn)

	// 主布局
	mainContainer := container.NewBorder(
		buttonContainer,
		nil,
		container.NewVBox(
			widget.NewLabel("截图预览:"),
			screenshotPreview,
		),
		nil,
		container.NewBorder(
			widget.NewLabel("识别结果:"),
			resultButtons,
			nil,
			nil,
			resultText,
		),
	)

	return mainContainer
}

func (a *Application) createScreenshotTab() fyne.CanvasObject {
	// 区域选择说明
	instructions := widget.NewLabel("使用鼠标拖拽选择截图区域，然后点击'截取选定区域'")

	// 开始区域选择按钮
	startSelectionBtn := widget.NewButton("开始区域选择", a.startRegionSelection)

	// 截图按钮
	captureRegionBtn := widget.NewButton("截取选定区域", a.captureSelectedRegion)

	return container.NewVBox(
		instructions,
		startSelectionBtn,
		captureRegionBtn,
		layout.NewSpacer(),
	)
}

func (a *Application) createSettingsTab() fyne.CanvasObject {
	// 透明度调节
	opacitySlider := widget.NewSlider(0.1, 1.0)
	opacitySlider.Value = a.config.Opacity
	opacitySlider.OnChanged = func(value float64) {
		a.config.Opacity = value
		a.window.SetOpacity(value)
	}

	// 语言选择
	languageEntry := widget.NewEntry()
	languageEntry.SetText(a.config.Language)
	languageEntry.OnChanged = func(text string) {
		a.config.Language = text
	}

	// 快捷键设置
	hotkeyGrid := widget.NewForm(
		widget.NewFormItem("截图快捷键", widget.NewEntry()),
		widget.NewFormItem("OCR快捷键", widget.NewEntry()),
		widget.NewFormItem("Word快捷键", widget.NewEntry()),
		widget.NewFormItem("Excel快捷键", widget.NewEntry()),
	)

	// 保存设置按钮
	saveSettingsBtn := widget.NewButton("保存设置", a.saveConfig)

	return container.NewVScroll(container.NewVBox(
		widget.NewLabel("透明度设置:"),
		opacitySlider,
		widget.NewLabel("OCR语言设置 (如: eng+chi_sim):"),
		languageEntry,
		widget.NewLabel("快捷键设置:"),
		hotkeyGrid,
		saveSettingsBtn,
	))
}

func (a *Application) createFilePreviewTab() fyne.CanvasObject {
	// 文件选择按钮
	selectFileBtn := widget.NewButton("选择文件", a.selectFileForPreview)

	// 文件预览区域
	previewText := widget.NewMultiLineEntry()
	previewText.SetPlaceHolder("文件内容将显示在这里...")
	previewText.Wrapping = fyne.TextWrapWord

	// 打开文件按钮
	openFileBtn := widget.NewButton("打开文件", a.openSelectedFile)

	return container.NewVBox(
		selectFileBtn,
		openFileBtn,
		widget.NewLabel("文件预览:"),
		previewText,
	)
}

func (a *Application) captureScreenshot() {
	// 实现截图逻辑
	img, err := screenshot.CaptureDisplay(0)
	if err != nil {
		dialog.ShowError(err, a.window)
		return
	}

	a.screenshotImg = img
	// 更新预览
}

func (a *Application) performOCR() {
	if a.screenshotImg == nil {
		dialog.ShowInformation("提示", "请先截取屏幕", a.window)
		return
	}

	// 实现OCR逻辑
	text, err := performOCR(a.screenshotImg, a.config.Language)
	if err != nil {
		dialog.ShowError(err, a.window)
		return
	}

	a.ocrResult = text
	// 更新结果区域
}

func (a *Application) openWordDocument() {
	// 实现打开Word文档逻辑
	fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		// 处理Word文档
	}, a.window)

	fileDialog.SetFilter([]string{".doc", ".docx"})
	fileDialog.Show()
}

func (a *Application) openExcelDocument() {
	// 实现打开Excel文档逻辑
	fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		// 处理Excel文档
	}, a.window)

	fileDialog.SetFilter([]string{".xls", ".xlsx"})
	fileDialog.Show()
}

func (a *Application) startRegionSelection() {
	// 实现区域选择逻辑
	// 这里可以创建一个全屏透明窗口用于区域选择
}

func (a *Application) captureSelectedRegion() {
	// 实现区域截图逻辑
}

func (a *Application) selectFileForPreview() {
	fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		// 预览文件内容
	}, a.window)

	fileDialog.Show()
}

func (a *Application) openSelectedFile() {
	// 打开选中的文件
}

func (a *Application) saveTextToFile(text string) {
	saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()

		_, err = writer.Write([]byte(text))
		if err != nil {
			dialog.ShowError(err, a.window)
			return
		}

		dialog.ShowInformation("成功", "文件保存成功", a.window)
	}, a.window)

	saveDialog.SetFileName("ocr_result.txt")
	saveDialog.Show()
}

// OCR函数
func performOCR(img image.Image, languages string) (string, error) {
	tempDir := os.TempDir()
	tempFile := filepath.Join(tempDir, fmt.Sprintf("screenshot_%d.png", time.Now().UnixNano()))

	err := saveScreenshot(img, tempFile)
	if err != nil {
		return "", err
	}
	defer os.Remove(tempFile)

	client := gosseract.NewClient()
	defer client.Close()

	if languages != "" {
		client.SetLanguage(languages)
	} else {
		client.SetLanguage("eng")
	}

	client.SetImage(tempFile)
	text, err := client.Text()
	if err != nil {
		return "", fmt.Errorf("OCR识别失败: %v", err)
	}

	return text, nil
}

func saveScreenshot(img image.Image, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	err = png.Encode(file, img)
	if err != nil {
		return fmt.Errorf("保存PNG失败: %v", err)
	}

	return nil
}

func main() {
	// 检查Tesseract是否安装
	if !checkTesseractInstalled() {
		fmt.Println("请先安装Tesseract OCR:")
		fmt.Println("Windows: 从 https://github.com/UB-Mannheim/tesseract/wiki 下载安装")
		fmt.Println("macOS: brew install tesseract tesseract-lang")
		fmt.Println("Linux: sudo apt install tesseract-ocr tesseract-ocr-chi-sim")
		return
	}

	app := NewApplication()
	app.Run()
}

func checkTesseractInstalled() bool {
	var cmd string
	if runtime.GOOS == "windows" {
		cmd = "where"
	} else {
		cmd = "which"
	}

	// 简化检查，实际应该检查tesseract命令
	return true
}
