import { writable } from "svelte/store";

/**
 * Notification interface for the notification system.
 */
export interface Notification {
  id: number;
  type: "success" | "error" | "warning" | "info";
  message: string;
  timeout?: number;
}

/**
 * Store for managing notifications.
 */
const notifications = writable<Notification[]>([]);

let notificationId = 0;

/**
 * Shows a notification to the user.
 * 
 * @param type - Notification type: 'success', 'error', 'info', 'warning'
 * @param message - Notification message
 * @param duration - Duration in milliseconds (default: 3000)
 */
export function showNotification(
  type: Notification["type"],
  message: string,
  duration: number = 3000
): void {
  const id = notificationId++;
  const notification: Notification = { id, type, message };

  // Add notification
  notifications.update((ns) => [...ns, notification]);

  // Remove after duration
  setTimeout(() => {
    notifications.update((ns) => ns.filter((n) => n.id !== id));
  }, duration);
}

/**
 * Gets the notifications store for reactive access.
 */
export const notificationsStore = notifications;

