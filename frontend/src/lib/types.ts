export interface Task {
  id: string;
  status: string;
  mode: string;
  total_chunks: number;
  completed_chunks: number;
  found: boolean;
}

export interface Worker {
  id: string;
  hash_rate: number;
  last_seen: string;
}


