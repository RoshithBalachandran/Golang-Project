document.addEventListener("DOMContentLoaded", async () => {
  const bookingsContainer = document.getElementById("bookings");
  const token = localStorage.getItem("adminToken");

  if (!token) {
    bookingsContainer.innerHTML = "<p>Please login first.</p>";
    return;
  }

  try {
    const res = await fetch("http://localhost:8080/admin/today", {
      headers: { Authorization: `Bearer ${token}` },
    });

    if (!res.ok) throw new Error("Failed to fetch bookings");

    const result = await res.json();
    if (!result.bookings || result.bookings.length === 0) {
      bookingsContainer.innerHTML = "<p>No pending bookings for today.</p>";
      return;
    }

    const staffList = await fetchStaffList(token);
    renderBookings(result.bookings, staffList);
  } catch (error) {
    console.error("Fetch error:", error);
    bookingsContainer.innerHTML = "<p>Error loading bookings. Try again later.</p>";
  }
});

async function fetchStaffList(token) {
  try {
    const res = await fetch("http://localhost:8080/admin/staffs", {
      headers: { Authorization: `Bearer ${token}` },
    });

    if (!res.ok) throw new Error("Failed to fetch staff list");

    const data = await res.json();
    return data.staff || [];
  } catch (error) {
    console.error("Error fetching staff list:", error);
    return [];
  }
}

function formatTime(dateString) {
  return dateString ? new Date(dateString).toLocaleString() : "—";
}

function renderBookings(bookings, staffList) {
  const container = document.getElementById("bookings");
  const table = document.createElement("table");
  table.classList.add("booking-table");

  table.innerHTML = `
    <tr>
      <th>ID</th>
      <th>User</th>
      <th>Car</th>
      <th>Vehicle Number</th>
      <th>Fuel</th>
      <th>KM</th>
      <th>Start Time</th>
      <th>End Time</th>
      <th>Status</th>
      <th>Staff</th>
      <th>Action</th>
    </tr>
  `;

  bookings.forEach((booking) => {
    const row = document.createElement("tr");
    const isAssigned = booking.Staff && booking.Staff.first_name;
    const isProcessing = booking.status?.toLowerCase() === "processing";

    if (isAssigned || isProcessing) {
      row.innerHTML = `
        <td>${booking.ID}</td>
        <td>${booking.User?.first_name || "N/A"}</td>
        <td>${booking.Car?.brand || "N/A"} ${booking.Car?.name || ""}</td>
         <td>${booking.vehicle_number || "N/A"}</td>
        <td>${booking.fuel_type || "N/A"}</td>
        <td>${booking.kilometers || "N/A"}</td>
        <td>${formatTime(booking.starting_time)}</td>
        <td>${formatTime(booking.ending_time)}</td>
        <td><span class="status ${booking.status.toLowerCase()}">${booking.status}</span></td>
        <td colspan="2"><strong style="color:green">${booking.Staff?.first_name || "Assigned"}</strong></td>
      `;
    } else {
      row.innerHTML = `
        <td>${booking.ID}</td>
        <td>${booking.User?.first_name || "N/A"}</td>
        <td>${booking.Car?.brand || "N/A"} ${booking.Car?.name || ""}</td>
        <td>${booking.vehicle_number || "N/A"}</td>
        <td>${booking.fuel_type || "N/A"}</td>
        <td>${booking.kilometers || "N/A"}</td>
        <td>${formatTime(booking.starting_time)}</td>
        <td>${formatTime(booking.ending_time)}</td>
        <td><span class="status ${booking.status.toLowerCase()}">${booking.status}</span></td>
        <td>
          <select id="staffSelect-${booking.ID}" class="staff-dropdown">
            <option value="">Select Staff</option>
            ${staffList.map(
              (staff) =>
                `<option value="${staff.ID}">${staff.first_name} ${staff.last_name || ""}</option>`
            ).join("")}
          </select>
        </td>
        <td>
          <button class="assign-btn" data-booking-id="${booking.ID}">Assign</button>
        </td>
      `;
    }

    table.appendChild(row);
  });

  container.innerHTML = "";
  container.appendChild(table);
}

document.addEventListener("click", async (e) => {
  if (e.target.classList.contains("assign-btn")) {
    const bookingId = e.target.getAttribute("data-booking-id");
    const select = document.getElementById(`staffSelect-${bookingId}`);
    const selectedStaffId = select?.value;
    const token = localStorage.getItem("adminToken");

    if (!selectedStaffId) {
      alert("Please select a staff member.");
      return;
    }

    try {
      const res = await fetch(`http://localhost:8080/admin/assign-staff/${bookingId}`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ staff_id: Number(selectedStaffId) }),
      });

      const result = await res.json();

      if (res.ok) {
        alert(result.message || "Staff assigned successfully.");
        window.location.reload();
      } else {
        alert(result.error || "Failed to assign staff.");
      }
    } catch (error) {
      console.error("Error assigning staff:", error);
      alert("Failed to assign staff.");
    }
  }
});
