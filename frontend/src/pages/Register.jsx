import { useState, useEffect } from "react";
import API from "../services/api";
import { useNavigate } from "react-router-dom";
import toast from "react-hot-toast";

export default function Register() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const nav = useNavigate();

  // ✅ If already logged in
  useEffect(() => {
    const token = localStorage.getItem("token");
    if (token) nav("/events");
  }, []);

  const register = async () => {
    try {
      await API.post("/register", { email, password });

      toast.success("Registered successfully");

      nav("/login");
    } catch (err) {
      toast.error("Registration failed");
    }
  };

  return (
    <div className="flex justify-center items-center h-screen">
      <div className="bg-white p-6 rounded shadow w-80">
        <h2 className="text-xl mb-4">Register</h2>

        <input
          className="border p-2 w-full mb-2"
          placeholder="Email"
          onChange={(e) => setEmail(e.target.value)}
        />

        <input
          className="border p-2 w-full mb-2"
          type="password"
          placeholder="Password"
          onChange={(e) => setPassword(e.target.value)}
        />

        <button
          onClick={register}
          className="bg-green-500 text-white w-full p-2"
        >
          Register
        </button>

        <p className="mt-3 text-center">
          Already have account?{" "}
          <span
            className="text-blue-500 cursor-pointer"
            onClick={() => nav("/login")}
          >
            Login
          </span>
        </p>
      </div>
    </div>
  );
}