document.addEventListener("DOMContentLoaded", function () {
  const token = localStorage.getItem("adminToken");
  const carsList = document.getElementById("carsList");
  const form = document.getElementById("addCarForm");

  // Show loading text initially
  carsList.innerHTML = "<p>Loading cars...</p>";

  // Fetch all cars from backend
  const fetchCars = async () => {
    try {
      const response = await fetch("http://localhost:8080/admin/cars", {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error(`Failed to fetch cars. Status: ${response.status}`);
      }

      const cars = await response.json();
      renderCars(cars);
    } catch (error) {
      console.error("Fetch error:", error);
      carsList.innerHTML = `<p class="error">Failed to load cars. ${error.message}</p>`;
    }
  };

  // Render cars in table format
  const renderCars = (cars) => {
    if (!Array.isArray(cars) || cars.length === 0) {
      carsList.innerHTML = "<p>No cars found.</p>";
      return;
    }

    let tableHTML = `
      <table class="car-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>Image</th>
            <th>Name</th>
            <th>Brand</th>
            <th>Fuel Type</th>
            <th>Description</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
    `;

    cars.forEach((car) => {
      tableHTML += `
        <tr>
          <td>${car.ID}</td>
          <td><img src="${car.image}" alt="${car.name}" class="table-img"/></td>
          <td>${car.name}</td>
          <td>${car.brand}</td>
          <td>${car.fuel_type}</td>
          <td>${car.description}</td>
          <td>
            <button class="edit-btn" onclick="editCar(${car.ID})">Edit</button>
            <button class="delete-btn" onclick="deleteCar(${car.ID}, this)">Delete</button>
          </td>
        </tr>
      `;
    });

    tableHTML += `</tbody></table>`;
    carsList.innerHTML = tableHTML;
  };

  // Handle add car form submit
  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const newCar = {
      name: document.getElementById("name").value,
      brand: document.getElementById("brand").value,
      fuel_type: document.getElementById("fuel_type").value,
      description: document.getElementById("description").value,
      image: document.getElementById("image").value,
    };

    try {
      const response = await fetch("http://localhost:8080/admin/car", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(newCar),
      });

      if (!response.ok) {
        throw new Error("Failed to add car");
      }

      form.reset();
      fetchCars();
    } catch (error) {
      console.error(error);
      alert("Error adding car: " + error.message);
    }
  });

  // Expose editCar globally
  window.editCar = (id) => {
    window.location.href = `/Admin-Dashbord/cars/edit-car.html?id=${id}`;
  };

  // Expose deleteCar globally
  window.deleteCar = async (id, buttonElement) => {
    if (!confirm("Are you sure you want to delete this car?")) return;

    buttonElement.disabled = true;
    buttonElement.textContent = "Deleting...";

    try {
      const response = await fetch(`http://localhost:8080/admin/car/${id}`, {
        method: "DELETE",
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
      console.log(token);
      
      console.log(response);
      

      if (!response.ok) {
        throw new Error(`Failed to delete car. Status: ${response.status}`);
      }

      alert("Car deleted successfully!");
      fetchCars();
    } catch (error) {
      console.error("Delete error:", error);
      alert("Error deleting car: " + error.message);
    } finally {
      buttonElement.disabled = false;
      buttonElement.textContent = "Delete";
    }
  };

  // Initial fetch
  fetchCars();
});
