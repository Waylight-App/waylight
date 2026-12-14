export const en = {
  'prompts.skip': 'Skip',
  'prompts.apply': 'Apply',
} as const;

declare module '../../../shared/i18n/registry' {
  interface FeatureMessages extends Record<keyof typeof en, string> {}
}
