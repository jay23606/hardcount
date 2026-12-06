// The Settings tabs that hold a form the Save button writes. Email and Team
// have no form to save, so the "Saved" pill must not show on them.
//
// Dependency-free so the unit tests can load it.

export const SETTINGS_FORM_TABS = ['general', 'invoicing', 'tax', 'payments'] as const

export type SettingsTab = (typeof SETTINGS_FORM_TABS)[number] | 'email' | 'team'

// savedPillShown: the "Saved" pill on the Settings header. It says the form
// is clean, so it only makes sense on a tab that has a form.
export function savedPillShown(tab: SettingsTab, hasChanges: boolean, loading: boolean): boolean {
  return (SETTINGS_FORM_TABS as readonly string[]).includes(tab) && !hasChanges && !loading
}
