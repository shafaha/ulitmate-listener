import { authService } from "./authService";

const USER_API_BASE_URL = "http://localhost:8002/api/v1";

const defaultHeaders = {
  "Content-Type": "application/json",
  Accept: "application/json",
};

const getHeaders = (includeAuth = true) => {
  const headers = { ...defaultHeaders };
  if (includeAuth) {
    const token = localStorage.getItem("accessToken");
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }
  return headers;
};

export const userService = {
  async getUserDetails() {
    try {
      console.log("userService: Fetching user details");
      const response = await fetch(`${USER_API_BASE_URL}/me`, {
        method: "GET",
        headers: getHeaders(true),
        credentials: "include",
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to fetch user details");
      }

      const data = await response.json();
      console.log("userService: User details response:", data);
      return data;
    } catch (error) {
      console.error("userService: Error fetching user details:", error);
      throw error;
    }
  },

  async updateUserDetails(userData) {
    try {
      console.log("userService: Updating user details:", userData);
      const response = await fetch(`${USER_API_BASE_URL}/me`, {
        method: "PUT",
        headers: getHeaders(true),
        credentials: "include",
        body: JSON.stringify(userData),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to update user details");
      }

      const data = await response.json();
      console.log("userService: Update response:", data);
      return data;
    } catch (error) {
      console.error("userService: Error updating user details:", error);
      throw error;
    }
  },
};
