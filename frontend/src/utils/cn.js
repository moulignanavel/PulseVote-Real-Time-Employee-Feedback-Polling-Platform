/**
 * Joins truthy class names cleanly for Tailwind CSS components.
 */
export function cn(...classes) {
  return classes.filter(Boolean).join(' ')
}
