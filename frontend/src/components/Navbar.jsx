import { Link, useNavigate } from "react-router-dom";
import { useState } from "react";

export default function Navbar() {
  const nav = useNavigate();
  const [dark, setDark] = useState(false);

  const logout = () => {
    localStorage.removeItem("token");
    nav("/login");
  };

  const toggleDark = () => {
    document.body.classList.toggle("dark");
    setDark(!dark);
  };

  return (
    <div className="bg-gradient-to-r from-indigo-600 to-purple-600 text-white p-4 flex justify-between items-center shadow-lg">
      <h1 className="text-xl font-bold">🎟 EventBook</h1>

      <div className="space-x-4">
        <Link to="/">Events</Link>
        <Link to="/bookings">Bookings</Link>

        <button onClick={toggleDark}>
          {dark ? "☀️" : "🌙"}
        </button>

        <button onClick={logout} className="bg-red-500 px-3 py-1 rounded">
          Logout
        </button>
      </div>
    </div>
  );
}