const API_BASE_URL = "http://localhost:8001/api/v1";
const USER_API_BASE_URL = "http://localhost:8002/api/v1";

const getHeaders = (includeAuth = false) => {
  const headers = {
    "Content-Type": "application/json",
    Accept: "application/json",
  };

  if (includeAuth) {
    const token = localStorage.getItem("accessToken");
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }

  return headers;
};

const handleFetchError = (error) => {
  console.error("Network error:", error);
  if (
    error.message === "Failed to fetch" ||
    error.message.includes("NS_ERROR_DOM_BAD_URI")
  ) {
    console.log("Ignoring NS_ERROR_DOM_BAD_URI error");
    return;
  }
  throw error;
};

export const authService = {
  async login(email, password) {
    console.log("authService: Preparing login request with:", {
      email,
      password,
    });

    const requestBody = { email, password };
    console.log("authService: Request body:", requestBody);

    try {
      const response = await fetch(`${API_BASE_URL}/login`, {
        method: "POST",
        headers: getHeaders(),
        credentials: "include",
        body: JSON.stringify(requestBody),
      });

      console.log("authService: Login response status:", response.status);

      if (!response.ok) {
        const error = await response
          .json()
          .catch(() => ({ message: "Login failed" }));
        console.error("authService: Login error response:", error);
        throw new Error(error.message || "Login failed");
      }

      const data = await response.json();
      console.log("authService: Login success response:", data);

      if (data.access_token) {
        localStorage.setItem("accessToken", data.access_token);
      }
      if (data.refresh_token) {
        localStorage.setItem("refreshToken", data.refresh_token);
      }

      // After successful login, get user details
      const userDetails = await this.getUserDetails();
      return { ...data, user: userDetails };
    } catch (error) {
      handleFetchError(error);
    }
  },

  async getUserDetails() {
    try {
      const response = await fetch(`${USER_API_BASE_URL}/me`, {
        method: "GET",
        headers: getHeaders(true),
        credentials: "include",
      });

      if (!response.ok) {
        if (response.status === 401) {
          localStorage.removeItem("accessToken");
          localStorage.removeItem("refreshToken");
          throw new Error("Session expired. Please login again.");
        }
        const error = await response.json();
        throw new Error(error.message || "Failed to fetch user details");
      }

      return await response.json();
    } catch (error) {
      console.error("Error fetching user details:", error);
      throw error;
    }
  },

  async signup(name, email, password) {
    console.log("authService: Preparing signup request with:", {
      name,
      email,
      password,
    });

    const requestBody = { name, email, password };
    console.log("authService: Request body:", requestBody);

    try {
      const response = await fetch(`${USER_API_BASE_URL}/signup`, {
        method: "POST",
        headers: getHeaders(),
        credentials: "include",
        body: JSON.stringify(requestBody),
      });

      console.log("authService: Signup response status:", response.status);

      if (!response.ok) {
        const error = await response
          .json()
          .catch(() => ({ message: "Signup failed" }));
        console.error("authService: Signup error response:", error);
        throw new Error(error.message || "Signup failed");
      }

      const data = await response.json();
      console.log("authService: Signup success response:", data);
      return data;
    } catch (error) {
      handleFetchError(error);
    }
  },

  async logout() {
    console.log("authService: Preparing logout request");
    try {
      const response = await fetch(`${API_BASE_URL}/logout`, {
        method: "POST",
        headers: getHeaders(true),
        credentials: "include",
      });
      console.log("authService: Logout response status:", response.status);
    } catch (error) {
      handleFetchError(error);
    } finally {
      localStorage.removeItem("accessToken");
      localStorage.removeItem("refreshToken");
    }
  },

  async refreshToken() {
    const refreshToken = localStorage.getItem("refreshToken");
    if (!refreshToken) {
      throw new Error("No refresh token available");
    }

    console.log("authService: Preparing token refresh request");
    try {
      const response = await fetch(`${API_BASE_URL}/refresh`, {
        method: "POST",
        headers: getHeaders(),
        credentials: "include",
        body: JSON.stringify({ refreshToken }),
      });

      console.log(
        "authService: Token refresh response status:",
        response.status
      );

      if (!response.ok) {
        throw new Error("Token refresh failed");
      }

      const data = await response.json();
      console.log("authService: Token refresh success response:", data);

      if (data.accessToken) {
        localStorage.setItem("accessToken", data.accessToken);
      }
      if (data.refreshToken) {
        localStorage.setItem("refreshToken", data.refreshToken);
      }
      return data;
    } catch (error) {
      handleFetchError(error);
    }
  },

  isAuthenticated() {
    return !!localStorage.getItem("accessToken");
  },
};
