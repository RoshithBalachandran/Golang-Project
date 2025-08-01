document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("adminToken");
  if (!token) {
    window.location.href = "/Admin-Dashbord/login/login.html";
    return;
  }

  try {
    const res = await fetch("http://localhost:8080/admin/dashboard", {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });

    const data = await res.json();
    const bookings = data.bookings || [];

    const bookingTableBody = document.getElementById("bookingTableBody");
    bookingTableBody.innerHTML = "";

    if (bookings.length === 0) {
      bookingTableBody.innerHTML = "<tr><td colspan='11'>No bookings found</td></tr>";
    } else {
      bookings.forEach((b, index) => {
        bookingTableBody.innerHTML += `
          <tr>
            <td>${index + 1}</td>
            <td>${b.user_name || "N/A"}</td>
            <td>${b.user_id || "N/A"}</td>
            <td>${b.user_email || "N/A"}</td>
            <td>${b.user_phone || "N/A"}</td>
            <td>${b.car_brand || "N/A"} ${b.car_model || ""}</td>
            <td>${b.vehicle_number || "N/A"}</td>
            <td>${b.kilometers || "N/A"}</td>
            <td>${b.fuel_type || "N/A"}</td>
            <td>${b.staff_name || "N/A"}</td>
            <td>${b.status || "Pending"}</td>
          </tr>`;
      });
    }
  } catch (error) {
    console.error("Error loading bookings:", error);
  }

  document.getElementById("logoutBtn").addEventListener("click", () => {
    localStorage.removeItem("adminToken");
window.location.href = "/Admin-dashbord/login.html";
  });
});
