document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("adminToken");
  if (!token) {
    window.location.href = "/Admin-Dashbord/login/login.html";
    return;
  }

  try {
    const res = await fetch("http://localhost:8080/admin/dashboard", {
      headers: { Authorization: `Bearer ${token}` },
    });

    const data = await res.json();
    const bookings = data.bookings || [];

    // Prepare data for chart
    const dayCounts = {};
    bookings.forEach((b) => {
      if (b.booking_time) {
        const date = new Date(b.booking_time);
        if (!isNaN(date.getTime())) {
          const localDate = date.toLocaleDateString("en-CA");
          dayCounts[localDate] = (dayCounts[localDate] || 0) + 1;
        }
      }
    });

    const sortedDates = Object.keys(dayCounts).sort();
    const bookingCounts = sortedDates.map(date => dayCounts[date]);

    // Render chart
    if (sortedDates.length > 0) {
      const ctx = document.getElementById("carChart").getContext("2d");

      new Chart(ctx, {
        type: "line",
        data: {
          labels: sortedDates,
          datasets: [{
            label: "Bookings per Day",
            data: bookingCounts,
            fill: true,
            tension: 0.5,
            borderColor: "rgba(0, 123, 255, 0.8)",
            backgroundColor: "rgba(0, 123, 255, 0.2)",
            pointBackgroundColor: "#007bff",
            pointBorderColor: "#fff",
            pointRadius: 5,
            pointHoverRadius: 7,
            borderWidth: 2,
          }]
        },
        options: {
          responsive: true,
          animation: { duration: 1000, easing: "easeInOutSine" },
          plugins: {
            title: {
              display: true,
              text: "📊 Daily Bookings",
              font: { size: 18, weight: "bold" },
              color: "#333"
            },
            tooltip: {
              mode: "index",
              intersect: false,
              callbacks: {
                label: context => ` ${context.parsed.y} booking(s)`
              }
            },
            legend: { display: false }
          },
          interaction: { mode: "nearest", axis: "x", intersect: false },
          scales: {
            x: {
              title: { display: true, text: "Date", font: { weight: "bold" } },
              ticks: { color: "#555", autoSkip: true, maxTicksLimit: 10 },
              grid: { display: false }
            },
            y: {
              beginAtZero: true,
              title: { display: true, text: "Bookings", font: { weight: "bold" } },
              ticks: { stepSize: 1, precision: 0, color: "#555" },
              grid: { color: "rgba(0,0,0,0.05)" }
            }
          }
        }
      });
    }

  } catch (error) {
    console.error("Failed to load chart data:", error);
  }

  // Logout functionality
  document.getElementById("logoutBtn").addEventListener("click", () => {
    localStorage.removeItem("adminToken");
window.location.href = "/Admin-dashbord/login.html";
  });
});
