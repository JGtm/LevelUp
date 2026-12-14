package i18n

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

// FormatDecimal écrit `v` avec au plus `maxDecimals` décimales selon les usages de la langue `l`
// (séparateur décimal, groupement des milliers) : « 465,73 » en français, « 465.73 » en anglais. Les
// zéros de fin sont omis. Une langue sans étiquette valide prend celle de Default.
func FormatDecimal(l Locale, v float64, maxDecimals int) string {
	return printerFor(l).Sprint(number.Decimal(v, number.MaxFractionDigits(maxDecimals)))
}

func printerFor(l Locale) *message.Printer {
	tag, err := language.Parse(IntlTag(l))
	if err != nil {
		tag = language.English
	}
	return message.NewPrinter(tag)
}
