document.addEventListener("DOMContentLoaded", () => {
  const token = localStorage.getItem("adminToken");
  const profileDiv = document.getElementById("profile");

  if (!token) {
    profileDiv.innerHTML = "<p>Please log in first.</p>";
    return;
  }

  fetchAdminProfile(token);
  handleProfileUpdate(token);
  setupLogout();
});

// Fetch admin profile details
async function fetchAdminProfile(token) {
  try {
    const res = await fetch("http://localhost:8080/admin/profile", {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });

    const admin = await res.json();
    console.log("Admin response:", admin);

    if (!res.ok || !admin.first_name) {
      document.getElementById("profile").innerHTML = "<p>Failed to load profile data.</p>";
      return;
    }

    populateProfileInfo(admin);
    populateProfileForm(admin);
  } catch (error) {
    console.error("Error fetching admin profile:", error);
    document.getElementById("profile").innerHTML = "<p>Failed to load profile data.</p>";
  }
}

// Fill visible admin profile card
function populateProfileInfo(admin) {
  document.getElementById("firstName").textContent = admin.first_name || "-";
  document.getElementById("lastName").textContent = admin.last_name || "-";
  document.getElementById("adminId").textContent = admin.id || "-";
  document.getElementById("adminEmail").textContent = admin.email || "-";
  document.getElementById("adminPhone").textContent = admin.phone_number || "-";
  document.getElementById("adminRole").textContent = admin.role === "1" ? "Admin" : admin.role || "-";
  document.getElementById("address").textContent = admin.address||"-";

  document.getElementById("adminJoined").textContent = admin.created_at
    ? new Date(admin.created_at).toLocaleString()
    : "-";
 
}

// Fill the form fields with admin's current data
  function populateProfileForm(admin) {
  document.getElementById("inputFirstName").value = admin.first_name || "";
  document.getElementById("inputLastName").value = admin.last_name || "";
  document.getElementById("inputEmail").value = admin.email || "";
  document.getElementById("inputPhone").value = admin.phone_number || "";
  document.getElementById("inputAddress").value = admin.address || "";
}

function handleProfileUpdate(token) {
  const updateForm = document.getElementById("updateProfileForm");
  if (!updateForm) return;

  updateForm.addEventListener("submit", async (e) => {
    e.preventDefault();

    const payload = {
      first_name: document.getElementById("inputFirstName").value.trim(),
      last_name: document.getElementById("inputLastName").value.trim(),
      email: document.getElementById("inputEmail").value.trim(), // Ignored in backend for now
      phone_number: document.getElementById("inputPhone").value.trim(),
      address: document.getElementById("inputAddress").value.trim(),
    };

    try {
      const res = await fetch("http://localhost:8080/admin/profileupdate", {
        method: "PATCH",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(payload),
      });

      const result = await res.json();

      if (res.ok) {
        alert("Profile updated successfully.");
        fetchAdminProfile(token);
      } else {
        alert(result.error || "Failed to update profile.");
      }
    } catch (error) {
      console.error("Update error:", error);
      alert("An error occurred while updating the profile.");
    }
  });
}


// Logout function
// function setupLogout() {
//   const logoutBtn = document.getElementById("logoutBtn");
//   if (logoutBtn) {
//     logoutBtn.addEventListener("click", () => {
//       localStorage.removeItem("adminToken");
//       window.location.href = "/Admin-Dashbord/login.html";
//     });
//   }
// }
