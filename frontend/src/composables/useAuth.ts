import { ref } from "vue";
import api from "../services/api";
import router from "../router";

const isLoading = ref(false);
const errorMessage = ref("");

// Nama yang ditampilkan untuk akun yang sedang masuk.
const displayName = ref(
  localStorage.getItem("name") || localStorage.getItem("username") || ""
);

function saveName(name = "") {
  localStorage.setItem("name", name);
  displayName.value = name || localStorage.getItem("username") || "";
}

function saveSession(data: {
  token: string;
  username: string;
  name: string;
  role: string;
}) {
  localStorage.setItem("token", data.token);
  localStorage.setItem("username", data.username);
  localStorage.setItem("role", data.role);
  saveName(data.name);
}

export function useAuth() {
  async function login(username: string, password: string) {
    isLoading.value = true;
    errorMessage.value = "";

    try {
      const response = await api.post("/login", { username, password });

      saveSession(response.data.data);
      router.push("/dashboard");
    } catch (err: any) {
      errorMessage.value =
        err.response?.data?.error || "Login gagal, coba lagi";
    } finally {
      isLoading.value = false;
    }
  }

  async function changePassword(current: string, next: string) {
    const response = await api.put("/me/password", {
      current_password: current,
      new_password: next,
    });
    saveSession(response.data.data);
  }

  // Admin bisa mengganti nama saat pemilik akunnya masih login.
  async function refreshName() {
    const response = await api.get("/me");
    saveName(response.data.name);
  }

  function logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("username");
    localStorage.removeItem("role");
    localStorage.removeItem("name");
    router.push("/login");
  }

  return {
    login,
    logout,
    changePassword,
    refreshName,
    displayName,
    isLoading,
    errorMessage,
  };
}
