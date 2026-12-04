import type { Task, Worker } from "./types";

async function handleResponse<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const errorText = await res.text();
    let errorMessage = `Request failed: ${res.status} ${res.statusText}`;
    try {
      const errorJson = JSON.parse(errorText);
      errorMessage = errorJson.error || errorJson.message || errorMessage;
    } catch {
      // If error text is not JSON, use it as the message
      if (errorText) {
        errorMessage = errorText;
      }
    }
    throw new Error(errorMessage);
  }
  return res.json();
}

export async function getTasks(): Promise<Task[]> {
  const res = await fetch("/api/tasks");
  return handleResponse<Task[]>(res);
}

export async function getWorkers(): Promise<Worker[]> {
  const res = await fetch("/api/workers");
  return handleResponse<Worker[]>(res);
}

export interface CreateTaskResponse {
  task_id: string;
  status: string;
}

export async function createTask(task: unknown): Promise<CreateTaskResponse> {
  const res = await fetch("/api/tasks", {
    method: "POST",
    body: JSON.stringify(task),
    headers: { "Content-Type": "application/json" },
  });
  return handleResponse<CreateTaskResponse>(res);
}

/**
 * Gets detailed information about a specific task.
 * @param taskId - The UUID of the task
 * @returns Task detail information
 */
export async function getTaskDetail(taskId: string): Promise<any> {
  const res = await fetch(`/api/tasks/${taskId}`);
  return handleResponse<any>(res);
}

/**
 * Updates a task's status (pause/stop/resume).
 * @param taskId - The UUID of the task
 * @param status - New status (pending, running, cancelled, etc.)
 */
export async function updateTaskStatus(taskId: string, status: string): Promise<void> {
  const res = await fetch(`/api/tasks/${taskId}`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
    headers: { "Content-Type": "application/json" },
  });
  await handleResponse<any>(res);
}

/**
 * Gets detailed information about a specific worker.
 * @param workerId - The ID of the worker
 * @returns Worker detail information
 */
export async function getWorkerDetail(workerId: string): Promise<any> {
  const res = await fetch(`/api/workers/${workerId}`);
  return handleResponse<any>(res);
}

/**
 * Removes a worker from the system.
 * @param workerId - The ID of the worker to remove
 */
export async function removeWorker(workerId: string): Promise<void> {
  const res = await fetch(`/api/workers/${workerId}`, {
    method: "DELETE",
  });
  await handleResponse<any>(res);
}

/**
 * Gets a list of available wordlist files.
 * @returns Array of wordlist information
 */
export async function getWordlists(): Promise<any[]> {
  const res = await fetch("/api/wordlists");
  return handleResponse<any[]>(res);
}

/**
 * Uploads a wordlist file to the server.
 * @param file - The file to upload
 * @returns Upload response with file information
 */
export async function uploadWordlist(file: File): Promise<any> {
  const formData = new FormData();
  formData.append("file", file);
  
  const res = await fetch("/api/wordlists/upload", {
    method: "POST",
    body: formData,
  });
  return handleResponse<any>(res);
}

/**
 * Re-export showNotification from stores for convenience.
 */
export { showNotification } from "./stores/notifications";


