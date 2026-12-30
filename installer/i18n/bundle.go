package insti18n

import "cli-tools/shared/i18n"

var dictEN = i18n.Dictionary{
	"HELP_USAGE":        "Usage: %s [OPTIONS]",
	"HELP_DESC":         "Installs or uninstalls all bundled CLI tools and their shell completions.",
	"HELP_OPT_UNINST":   "  --uninstall   Remove installed tools, completions, and this installer",
	"HELP_OPT_H":        "  -h, --help      Show this help message and exit",
	"INCLUDED_TOOLS":    "Bundled tools (%d): %s",
	"NO_TOOLS":          "Error: No tools found inside this installer bundle.",
	"PROMPT_TITLE":      "Where do you want to install the tools?",
	"PROMPT_UNINST":     "Where do you want to uninstall the tools from?",
	"OPT_1":             "  1) Local   (current user only)",
	"OPT_2":             "  2) System  (all users) [requires elevated privileges]",
	"READ_OPT":          "Select an option [1/2] (default 1): ",
	"INVALID_OPT":       "Invalid option. Operation cancelled.",
	"INSTALLING":        "Installing tools and completions...",
	"UNINSTALLING":      "Uninstalling tools and completions...",
	"OK_TOOL":           "✔ Installed tool:",
	"OK_COMP":           "✔ Installed completion:",
	"OK_SELF":           "✔ Installer saved at:",
	"REM_ITEM":          "✔ Removed:",
	"PATH_WARN":         "Note: '%s' is not in your PATH.",
	"SOURCE_HINT":       "To activate completions in this session run:",
	"DONE_INSTALL":      "Installation completed successfully.",
	"DONE_UNINSTALL":    "Uninstallation completed successfully.",
}

var dictES = i18n.Dictionary{
	"HELP_USAGE":        "Uso: %s [OPCIONES]",
	"HELP_DESC":         "Instala o desinstala todas las herramientas CLI empaquetadas y sus autocompletados.",
	"HELP_OPT_UNINST":   "  --uninstall   Elimina las herramientas instaladas, autocompletados y este instalador",
	"HELP_OPT_H":        "  -h, --help      Muestra esta ayuda y sale",
	"INCLUDED_TOOLS":    "Herramientas incluidas (%d): %s",
	"NO_TOOLS":          "Error: No se encontraron herramientas dentro de este instalador.",
	"PROMPT_TITLE":      "¿Dónde deseas instalar las herramientas?",
	"PROMPT_UNINST":     "¿De dónde deseas desinstalar las herramientas?",
	"OPT_1":             "  1) Local   (solo el usuario actual)",
	"OPT_2":             "  2) Sistema (todos los usuarios) [requiere permisos elevados]",
	"READ_OPT":          "Selecciona una opción [1/2] (por defecto 1): ",
	"INVALID_OPT":       "Opción inválida. Operación cancelada.",
	"INSTALLING":        "Instalando herramientas y autocompletados...",
	"UNINSTALLING":      "Desinstalando herramientas y autocompletados...",
	"OK_TOOL":           "✔ Herramienta instalada:",
	"OK_COMP":           "✔ Autocompletado instalado:",
	"OK_SELF":           "✔ Instalador guardado en:",
	"REM_ITEM":          "✔ Eliminado:",
	"PATH_WARN":         "Nota: '%s' no está en tu PATH.",
	"SOURCE_HINT":       "Para activar los autocompletados en esta sesión ejecuta:",
	"DONE_INSTALL":      "Instalación completada con éxito.",
	"DONE_UNINSTALL":    "Desinstalación completada con éxito.",
}

func NewTranslator() *i18n.Translator {
	return i18n.New(map[string]i18n.Dictionary{
		"en": dictEN,
		"es": dictES,
	})
}
