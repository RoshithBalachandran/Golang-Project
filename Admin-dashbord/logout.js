document.getElementById("logoutBtn").addEventListener("click", async function () {
  const refreshToken = localStorage.getItem("adminRefreshToken");

  if (!refreshToken) {
    alert("Already logged out.");
    window.location.href = "/Admin-dashbord/login.html";  // ✅ correct
    return;
  }

  try {
    const response = await fetch("http://127.0.0.1:8080/admin/logout", {
      method: "POST",
      headers: {
        "Authorization": `Bearer ${refreshToken}`,
      },
    });

    const result = await response.json();

    if (response.ok) {
      // Clear tokens
      localStorage.removeItem("adminToken");
      localStorage.removeItem("adminRefreshToken");

      alert("Logout successful.");
      window.location.href = "/Admin-dashbord/login.html";  // ✅ correct
    } else {
      alert(result.error || "Logout failed.");
    }
  } catch (error) {
    console.error("Logout error:", error);
    alert("Something went wrong while logging out.");
  }
});
