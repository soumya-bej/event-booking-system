import { useEffect, useState } from "react";
import API from "../services/api";
import toast from "react-hot-toast";

export default function MyBookings() {
  const [data, setData] = useState([]);

  useEffect(() => {
    API.get("/my-bookings").then((res) => setData(res.data));
  }, []);

  const cancel = async (id) => {
    await API.post("/cancel", { booking_id: id });

    toast.success("Cancelled");

    setData((prev) => prev.filter((b) => b.ID !== id));
  };

  return (
    <div className="p-8">
      <h2 className="text-2xl mb-4">📄 Bookings</h2>

      {data.map((b) => (
        <div
          key={b.ID}
          className="bg-white p-4 mb-2 rounded shadow flex justify-between"
        >
          <div>
            {b.Event.name} - Seat {b.Seat.Number}
          </div>

          <button
            onClick={() => cancel(b.ID)}
            className="bg-red-500 px-3 text-white rounded"
          >
            Cancel
          </button>
        </div>
      ))}
    </div>
  );
}