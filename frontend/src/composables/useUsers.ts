import { ref } from "vue";
import api from "../services/api";

export interface User {
  id: number;
  username: string;
  name: string; // kosong berarti memakai username
  role: string;
  created_at: string;
}

export const roles = [
  { value: "painter", label: "Pelukis" },
  { value: "admin", label: "Admin" },
];

export function roleLabel(value: string) {
  return roles.find((role) => role.value === value)?.label ?? value;
}

export const userLabel = (user: Pick<User, "name" | "username">) =>
  user.name || user.username;

export function useUsers() {
  const users = ref<User[]>([]);
  const isLoading = ref(false);

  // Akun yang sudah dihapus tetap tampil dengan username-nya.
  function nameOf(username: string) {
    const user = users.value.find((u) => u.username === username);
    return user ? userLabel(user) : username;
  }

  async function fetchAll() {
    isLoading.value = true;
    try {
      const response = await api.get("/users");
      users.value = response.data.data || [];
    } finally {
      isLoading.value = false;
    }
  }

  async function create(payload: {
    username: string;
    name: string;
    password: string;
    role: string;
  }) {
    await api.post("/users", payload);
    await fetchAll();
  }

  async function update(
    id: number,
    payload: { name: string; role: string; password: string }
  ) {
    await api.put(`/users/${id}`, payload);
    await fetchAll();
  }

  async function remove(id: number) {
    await api.delete(`/users/${id}`);
    await fetchAll();
  }

  return { users, isLoading, nameOf, fetchAll, create, update, remove };
}
