/*
 * NightForge Zen Browser adapter ({theme_name}, {mode})
 * Managed by theme-adapter. Zen/Gecko loads chrome/userChrome.css only when
 * toolkit.legacyUserProfileCustomizations.stylesheets is true in user.js or
 * about:config, and changes take effect on browser restart.
 * Existing zen-themes.css (Zen Mods) is left untouched.
 */

:root {
  --zen-primary-color: {accent} !important;
  --zen-colors-primary: {dark_background} !important;
  --zen-colors-secondary: {lighter_background} !important;
  --zen-colors-tertiary: {background} !important;
  --zen-colors-border: {muted} !important;
  --zen-dialog-background: {background} !important;
  --zen-main-browser-background: {background} !important;
  --zen-themed-toolbar-bg: {dark_background} !important;
  --toolbar-bgcolor: {dark_background} !important;
  --toolbar-color: {foreground} !important;
  --lwt-accent-color: {dark_background} !important;
  --lwt-text-color: {foreground} !important;
  --arrowpanel-background: {background} !important;
  --arrowpanel-color: {foreground} !important;
  --arrowpanel-border-color: {muted} !important;
  --focus-outline-color: {accent} !important;
  --toolbar-field-background-color: {lighter_background} !important;
  --toolbar-field-color: {foreground} !important;
  --toolbar-field-focus-background-color: {background} !important;
  --toolbar-field-focus-color: {foreground} !important;
  --toolbar-field-border-color: {muted} !important;
  --zen-selection-bg: {selection} !important;
}

#navigator-toolbox,
#sidebar-box,
#zen-appcontent-navbar-container {
  background-color: {dark_background} !important;
  color: {foreground} !important;
}

#urlbar-background {
  background-color: {lighter_background} !important;
  border-color: {muted} !important;
}
