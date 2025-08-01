document.addEventListener("DOMContentLoaded", () => {
  const BASE_URL = "http://localhost:8080";
  const token = localStorage.getItem("adminToken");

  if (!token) {
    window.location.href = "/Admin-Dashbord/login/login.html";
    return;
  }

  const tbody = document.getElementById("usersTableBody");
  const errorMsg = document.getElementById("errorMsg");
  const form = document.getElementById("addUserForm");
  const submitBtn = document.getElementById("submitBtn");
  const cancelEditBtn = document.getElementById("cancelEditBtn");
  const formTitle = document.getElementById("formTitle");

  // Form fields
  const userIdField = document.getElementById("userId");
  const firstName = document.getElementById("firstName");
  const lastName = document.getElementById("lastName");
  const email = document.getElementById("userEmail");
  const phone = document.getElementById("phone");
  const address = document.getElementById("address");
  const password = document.getElementById("password");

  let isEditing = false;

  loadUsers();

  function loadUsers() {
    fetch(`${BASE_URL}/admin/allusers`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
      .then((res) => res.json())
      .then((users) => {
        tbody.innerHTML = "";

        const filteredUsers = users.filter((user) => user.role == "3");

        if (filteredUsers.length === 0) {
          tbody.innerHTML = "<tr><td colspan='7'>No staff found.</td></tr>";
          return;
        }

        filteredUsers.forEach((user) => {
          const fullName = `${user.first_name || ""} ${user.last_name || ""}`.trim();
          const row = document.createElement("tr");

          row.innerHTML = `
            <td>${user.ID}</td>
            <td>${fullName || "-"}</td>
            <td>${user.email}</td>
            <td>${user.role}</td>
            <td>${user.phone_number || "-"}</td>
            <td>${user.address || "-"}</td>
          `;

          const actionsTd = document.createElement("td");

          const editBtn = document.createElement("button");
          editBtn.textContent = "Edit";
          editBtn.addEventListener("click", () => editUser(user));

          const deleteBtn = document.createElement("button");
          deleteBtn.textContent = "Delete";
          deleteBtn.addEventListener("click", () => deleteUser(user.ID));

          actionsTd.appendChild(editBtn);
          actionsTd.appendChild(deleteBtn);
          row.appendChild(actionsTd);

          tbody.appendChild(row);
        });
      })
      .catch((err) => {
        console.error(err);
        errorMsg.textContent = "Failed to load staff.";
        tbody.innerHTML = "<tr><td colspan='7'>Error loading staff.</td></tr>";
      });
  }

  function deleteUser(id) {
    if (!confirm("Are you sure you want to delete this user?")) return;

    fetch(`${BASE_URL}/admin/user/${id}`, {
      method: "DELETE",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
      .then((res) => res.json())
      .then((res) => {
        alert(res.message || "User deleted");
        loadUsers();
      })
      .catch((err) => {
        console.error(err);
        alert("Something went wrong while deleting.");
      });
  }

  function editUser(user) {
    isEditing = true;
    userIdField.value = user.ID;
    firstName.value = user.first_name || "";
    lastName.value = user.last_name || "";
    email.value = user.email || "";
    phone.value = user.phone_number || "";
    address.value = user.address || "";
    password.value = "";

    submitBtn.textContent = "Update Staff";
    formTitle.textContent = "Edit Staff";
    cancelEditBtn.style.display = "inline-block";
  }

  cancelEditBtn.addEventListener("click", () => {
    form.reset();
    isEditing = false;
    submitBtn.textContent = "Add User";
    formTitle.textContent = "Add Staff";
    cancelEditBtn.style.display = "none";
  });

  form.addEventListener("submit", async function (e) {
    e.preventDefault();

    const payload = {
      first_name: firstName.value.trim(),
      last_name: lastName.value.trim(),
      phone_number: phone.value.trim(),
      email: email.value.trim(),
      password:password.value.trim(),
      address: address.value.trim(),
      // role: 3,
    };

    if (!isEditing && password.value.trim()) {
      payload.password = password.value.trim();
    }

    try {
      let url, method;

      if (isEditing) {
        const id = userIdField.value;
       url = `${BASE_URL}/admin/staff/${id}`;

        method = "PUT";
      } else {
        url = `${BASE_URL}/admin/addstaff`;
        method = "POST";
      }

      const res = await fetch(url, {
        method :method,
        
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(payload),
      });

      const result = await res.json();

      if (res.ok) {
        alert(result.message || (isEditing ? "Staff updated!" : "Staff added!"));
        form.reset();
        isEditing = false;
        submitBtn.textContent = "Add User";
        formTitle.textContent = "Add Staff";
        cancelEditBtn.style.display = "none";
        loadUsers();
      } else {
        alert(result.error || "Something went wrong while submitting.");
      }
    } catch (err) {
      console.error("Form submit error:", err);
      alert("Failed to submit the form. Please check your network or server.");
    }
  });
});
