import { useEffect, useState } from "react";
import API from "../services/api";
import { useNavigate } from "react-router-dom";
import { motion } from "framer-motion";

export default function Events() {
  const [events, setEvents] = useState([]);
  const nav = useNavigate();

  useEffect(() => {
    API.get("/events").then((res) => setEvents(res.data));
  }, []);

  return (
    <div className="p-8">
      <h2 className="text-3xl text-center mb-6">🎉 Events</h2>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {events.map((e) => (
          <motion.div
            whileHover={{ scale: 1.05 }}
            key={e.id}
            className="bg-white p-5 rounded-xl shadow-lg"
          >
            <h3 className="text-xl font-bold">{e.name}</h3>

            <p>
              {e.available_seats}/{e.total_seats}
            </p>

            <button
              onClick={() => nav(`/seats/${e.id}`)}
              className="mt-3 bg-indigo-600 text-white px-4 py-2 rounded"
            >
              View Seats
            </button>
          </motion.div>
        ))}
      </div>
    </div>
  );
}