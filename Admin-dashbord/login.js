document.getElementById("loginForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  const email = document.getElementById("email").value.trim();
  const password = document.getElementById("password").value.trim();
  const errorElem = document.getElementById("error");

  try {
   const response = await fetch("http://127.0.0.1:8080/admin/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password })
    });

    const result = await response.json();

    if (response.ok && result.access_token&& result.refresh_token) {
      localStorage.setItem("adminToken", result.access_token);
      localStorage.setItem("adminRefreshToken", result.refresh_token);
      window.location.href = "/Admin-dashbord/dashbord/dashboard.html";

    } else {
      errorElem.textContent = result.error || "Invalid credentials";
    }
  } catch (err) {
    console.error(err);
    errorElem.textContent = "Server error. Try again.";
  }
});

