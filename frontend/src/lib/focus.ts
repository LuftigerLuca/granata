/**
 * A ref that moves the focus to a heading when it appears. For content that replaces
 * the button that was pressed; it also scrolls to the start of the new content.
 */
export const focusHeading = (heading: HTMLElement | null) => heading?.focus();
