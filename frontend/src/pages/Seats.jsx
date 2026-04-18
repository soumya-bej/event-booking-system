import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import API from "../services/api";
import toast from "react-hot-toast";

export default function Seats() {
  const { id } = useParams();
  const nav = useNavigate();
  const [seats, setSeats] = useState([]);

  useEffect(() => {
    API.get(`/events/${id}/seats`).then((res) =>
      setSeats(res.data)
    );
  }, [id]);

  const bookSeat = async (seatId) => {
    try {
      await API.post("/book", {
        event_id: Number(id),
        seat_id: seatId,
      });

      toast.success("Booked!");
      nav("/bookings");
    } catch {
      toast.error("Failed");
    }
  };

  return (
    <div className="p-8 text-center">
      <h2 className="text-2xl mb-4">🎬 Seats</h2>

      <div className="grid grid-cols-4 md:grid-cols-6 gap-3 justify-center">
        {seats.map((s) => (
          <button
            key={s.ID}
            disabled={s.Status === "booked"}
            onClick={() => bookSeat(s.ID)}
            className={`w-12 h-12 text-white rounded ${
              s.Status === "booked"
                ? "bg-red-500"
                : "bg-green-500"
            }`}
          >
            {s.Number}
          </button>
        ))}
      </div>
    </div>
  );
}