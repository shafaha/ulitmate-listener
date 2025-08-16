const REQUEST_API_BASE_URL = "http://localhost:8003/api";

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

const handleFetchError = (error) => {
  if (error.name === "TypeError" && error.message === "Failed to fetch") {
    throw new Error(
      "Unable to connect to the server. Please check if the server is running and try again."
    );
  }
  throw error;
};

export const requestService = {
  async createRequest(requestData) {
    try {
      console.log("requestService: Creating request:", requestData);
      const response = await fetch(`${REQUEST_API_BASE_URL}/requests`, {
        method: "POST",
        headers: getHeaders(true),
        credentials: "include",
        mode: "cors",
        body: JSON.stringify(requestData),
      });

      if (!response.ok) {
        const errorData = await response
          .json()
          .catch(() => ({ message: "Server error" }));
        throw new Error(errorData.message || "Failed to create request");
      }

      const data = await response.json();
      console.log("requestService: Create request response:", data);
      return data;
    } catch (error) {
      console.error("requestService: Error creating request:", error);
      handleFetchError(error);
    }
  },

  async getRequests() {
    try {
      console.log("requestService: Fetching requests");
      const response = await fetch(`${REQUEST_API_BASE_URL}/requests`, {
        method: "GET",
        headers: getHeaders(true),
        credentials: "include",
        mode: "cors",
      });

      if (!response.ok) {
        const errorData = await response
          .json()
          .catch(() => ({ message: "Server error" }));
        throw new Error(errorData.message || "Failed to fetch requests");
      }

      const data = await response.json();
      console.log("requestService: Get requests response:", data);
      return data;
    } catch (error) {
      console.error("requestService: Error fetching requests:", error);
      handleFetchError(error);
    }
  },

  async getRequestById(requestId) {
    try {
      console.log("requestService: Fetching request:", requestId);
      const response = await fetch(
        `${REQUEST_API_BASE_URL}/requests/${requestId}`,
        {
          method: "GET",
          headers: getHeaders(true),
          credentials: "include",
          mode: "cors",
        }
      );

      if (!response.ok) {
        const errorData = await response
          .json()
          .catch(() => ({ message: "Server error" }));
        throw new Error(errorData.message || "Failed to fetch request");
      }

      const data = await response.json();
      console.log("requestService: Get request response:", data);
      return data;
    } catch (error) {
      console.error("requestService: Error fetching request:", error);
      handleFetchError(error);
    }
  },
};
