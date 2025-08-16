import { createContext, useContext, useState, useEffect } from "react";
import { authService } from "../services/authService";

const AuthContext = createContext(null);

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const checkAuth = async () => {
      try {
        if (authService.isAuthenticated()) {
          const userDetails = await authService.getUserDetails();
          setUser(userDetails);
        }
      } catch (error) {
        console.error("Error checking auth:", error);
        localStorage.removeItem("accessToken");
        localStorage.removeItem("refreshToken");
        setUser(null);
      } finally {
        setLoading(false);
      }
    };
    checkAuth();
  }, []);

  const login = async (email, password) => {
    console.log("AuthContext: Attempting login with:", { email, password });
    setLoading(true);
    try {
      const response = await authService.login(email, password);
      console.log("AuthContext: Login response:", response);
      setUser(response.user);
      return response;
    } catch (error) {
      console.error("AuthContext: Login error:", error);
      setUser(null);
      throw error;
    } finally {
      setLoading(false);
    }
  };

  const signup = async (name, email, password) => {
    console.log("AuthContext: Attempting signup with:", {
      name,
      email,
      password,
    });
    setLoading(true);
    try {
      const response = await authService.signup(name, email, password);
      console.log("AuthContext: Signup response:", response);
      return response;
    } catch (error) {
      console.error("AuthContext: Signup error:", error);
      throw error;
    } finally {
      setLoading(false);
    }
  };

  const logout = async () => {
    console.log("AuthContext: Attempting logout");
    setLoading(true);
    try {
      await authService.logout();
      setUser(null);
    } catch (error) {
      console.error("AuthContext: Logout error:", error);
      throw error;
    } finally {
      setLoading(false);
    }
  };

  const value = {
    user,
    loading,
    login,
    signup,
    logout,
    isAuthenticated: !!user,
  };

  return (
    <AuthContext.Provider value={value}>
      {!loading && children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
};
