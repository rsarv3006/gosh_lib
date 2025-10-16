package shellapi

import (
	"fmt"
)

// Color formatting functions for enhanced config output
// These work with the color support we implemented in spawner.go

// Colorize text with ANSI color code
func Colorize(text string, colorCode string) string {
	return "\033[" + colorCode + "m" + text + "\033[0m"
}

// Red text color
func Red(text string) string {
	return Colorize(text, "31")
}

// Green text color
func Green(text string) string {
	return Colorize(text, "32")
}

// Yellow text color
func Yellow(text string) string {
	return Colorize(text, "33")
}

// Blue text color
func Blue(text string) string {
	return Colorize(text, "34")
}

// Purple (magenta) text color
func Purple(text string) string {
	return Colorize(text, "35")
}

// Cyan text color
func Cyan(text string) string {
	return Colorize(text, "36")
}

// White text color
func White(text string) string {
	return Colorize(text, "37")
}

// Reset formatting
func Reset() string {
	return "\033[0m"
}

// Bold text formatting
func Bold(text string) string {
	return Colorize(text, "1")
}

// Underline text formatting
func Underline(text string) string {
	return Colorize(text, "4")
}

// Italic text formatting
func Italic(text string) string {
	return Colorize(text, "3")
}

// Dim text (faded) formatting
func Dim(text string) string {
	return Colorize(text, "2")
}

// Success (green bold) text
func Success(text string) string {
	return Green(Bold(text))
}

// Error (red bold) text  
func Error(text string) string {
	return Red(Bold(text))
}

// Warning (yellow bold) text
func Warning(text string) string {
	return Yellow(Bold(text))
}

// Info (blue bold) text
func Info(text string) string {
	return Blue(Bold(text))
}

// Debug (cyan dim) text
func Debug(text string) string {
	return Colorize(text, "36") + Dim(text)
}

// Highlight (cyan bold) text
func Highlight(text string) string {
	return Cyan(Bold(text))
}

// Success checkmarks with color
func Ok(text string) string {
	return Green("✓") + " " + text
}

// Error checkmarks with color
func Fail(text string) string {
	return Red("❌") + " " + text
}

// Warning checkmarks with color
func Warn(text string) string {
	return Yellow("⚠") + " " + text
}

// InfoMessage checkmarks with color (avoid conflict with Info function)
func InfoMessage(text string) string {
	return Blue("ℹ") + " " + text
}

// Question prompt with color
func Question(text string) string {
    return Blue("❓") + " " + text
}

// Checkmark with color (for status messages)
func Check(text string) string {
    return Green("✅") + " " + text
}

// Cross mark with color (for failed operations)
func Cross(text string) string {
    return Red("✗") + " " + text
}

// Bullet point with color
func Bullet(text string) string {
    return Cyan("•") + " " + text
}

// Arrow pointer with color
func Arrow(text string) string {
    return Cyan("→") + " " + text
}

// Right arrow with color
func RightArrow(text string) string {
    return Cyan("→") + " " + text
}

// Left arrow with color
func LeftArrow(text string) string {
    return Cyan("←") + " " + text
}

// Diamond with color
func Diamond(text string) string {
    return Purple("<>") + " " + text
}

// Circle with color
func Circle(text string) string {
    return Blue("●") + " " + text
}

// Star with color
func Star(text string) string {
    return Yellow("⭐") + " " + text
}



// Bang for attention
func Bang(text string) string {
    return Red("🔴") + " " + text
}

// Plus for additions
func Plus(text string) string {
    return Green("+") + " " + text
}

// Minus for deletions
func Minus(text string) string {
    return Red("−") + " " + text
}

// Equals for equality checks
func Equals(text string) string {
    return Yellow("≡") + " " + text
}

// Not equal for inequality checks
func NotEqual(text string) string {
    return Yellow("≠") + " " + text
}

// Double quote for displaying literal values
func Quote(text string) string {
	return Yellow(`"` + text + `"`) + Yellow(" # ")
}

// Format a message with checkmark and label
func Status(status, msg string) string {
    statusIcon := Check("✅")
    statusColor := Colorize(status, "32")
    return fmt.Sprintf("%s %s %s", statusIcon, statusColor, msg)
}



// Format a warning message with triangle and label  
func WarnMsg(label, msg string) string {
    warnIcon := Warning("⚠")
    warnColor := Colorize(label, "33")
    return fmt.Sprintf("%s %s: %s", warnIcon, warnColor, msg)
}

// Format info message with info icon and label
func InfoMsg(label, msg string) string {
    infoIcon := Info("ℹ")
    infoColor := Colorize(label, "34")  
    return fmt.Sprintf("%s %s: %s", infoIcon, infoColor, msg)
}

// Format debug message with bullet point and label
func DebugMsg(label, msg string) string {
    debugIcon := Debug("!")  
    debugColor := Colorize(label, "36")
    return fmt.Sprintf("%s %s: %s", debugIcon, debugColor, msg)
}

// Format a success message with result
func SuccessMsg(result string) string {
    return Status("✓", result)
}

// Format an error message with result
func ErrorOutput(result string) string {
    icon := Cross("❌")
    color := Colorize("ERROR", "91")
    return fmt.Sprintf("%s %s: %s", icon, color, result)
}

// Format a message with icon
func IconMsg(icon, message string) string {
    iconColor := Colorize(icon, "37")
    return fmt.Sprintf("%s %s", iconColor, message)
}
