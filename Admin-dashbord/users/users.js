// users.js
document.addEventListener("DOMContentLoaded", () => {
  const BASE_URL = "http://localhost:8080";
  const token = localStorage.getItem("adminToken");

  if (!token) {
    window.location.href = "/Admin-Dashbord/login/login.html";
    return;
  }

  const tbody = document.getElementById("usersTableBody");
  const form = document.getElementById("addUserForm");
  const userId = document.getElementById("userId");
  const firstName = document.getElementById("firstName");
  const lastName = document.getElementById("lastName");
  const email = document.getElementById("userEmail");
  const phone = document.getElementById("phone");
  const address = document.getElementById("address");
  const password = document.getElementById("password");
  const submitBtn = document.getElementById("submitBtn");
  const cancelBtn = document.getElementById("cancelEdit");
  const formTitle = document.getElementById("formTitle");
  const errorMsg = document.getElementById("errorMsg");
  const backBtn = document.getElementById("backBtn");

  function resetFormToAddMode() {
    userId.value = "";
    firstName.value = "";
    lastName.value = "";
    email.value = "";
    phone.value = "";
    address.value = "";
    password.value = "";
    submitBtn.textContent = "Add User";
    cancelBtn.style.display = "none";
    backBtn.style.display = "none";
    formTitle.textContent = "Add New User";
  }

  cancelBtn.addEventListener("click", resetFormToAddMode);
  backBtn.addEventListener("click", resetFormToAddMode);

  form.addEventListener("submit", async function (e) {
    e.preventDefault();

    const payload = {
      first_name: firstName.value.trim(),
      last_name: lastName.value.trim(),
      email: email.value.trim(),
      phone_number: phone.value.trim(),
      address: address.value.trim(),
      password: password.value.trim(),
    };

    const isEdit = !!userId.value;
    const url = isEdit
      ? `${BASE_URL}/admin/user/${userId.value}`
      : `${BASE_URL}/admin/adduser`;
    const method = isEdit ? "PATCH" : "POST";

    try {
      const res = await fetch(url, {
        method,
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(payload),
      });

      const result = await res.json();
      if (!res.ok) {
        alert(result.error || "Operation failed.");
        return;
      }

      alert(result.message || (isEdit ? "User updated!" : "User added!"));
      resetFormToAddMode();
      loadUsers();
    } catch (err) {
      console.error(err);
      alert("Server error.");
    }
  });

  function loadUsers() {
    fetch(`${BASE_URL}/admin/allusers`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
      .then((res) => res.json())
      .then((users) => {
        tbody.innerHTML = "";
        const filtered = users.filter((u) => u.role == "2");

        if (filtered.length === 0) {
          tbody.innerHTML = "<tr><td colspan='6'>No users found.</td></tr>";
          return;
        }

        filtered.forEach((u) => {
          const row = document.createElement("tr");
          row.innerHTML = `
            <td>${u.ID}</td>
            <td>${u.first_name} ${u.last_name}</td>
            <td>${u.email}</td>
            <td>${u.role}</td>
            <td>${u.phone_number}</td>
            <td>
              <button onclick='editUser(${JSON.stringify(u)})'>Edit</button>
              <button onclick='deleteUser(${u.ID})'>Delete</button>
            </td>`;
          tbody.appendChild(row);
        });
      })
      .catch((err) => {
        console.error(err);
        errorMsg.textContent = "Failed to load users.";
      });
  }

  window.editUser = function (u) {
    userId.value = u.ID;
    firstName.value = u.first_name;
    lastName.value = u.last_name;
    email.value = u.email;
    phone.value = u.phone_number || "";
    address.value = u.address || "";
    password.value = ""; // always empty

    submitBtn.textContent = "Update User";
    cancelBtn.style.display = "inline-block";
    backBtn.style.display = "inline-block";
    formTitle.textContent = "Edit User";
  };

  window.deleteUser = function (id) {
    if (!confirm("Are you sure?")) return;

    fetch(`${BASE_URL}/admin/user/${id}`, {
      method: "DELETE",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
      .then((res) => res.json())
      .then((res) => {
        if (res.error) {
          alert(res.error);
        } else {
          alert("User deleted");
          loadUsers();
        }
      })
      .catch((err) => {
        console.error(err);
        alert("Failed to delete user.");
      });
  };

  loadUsers();
});
