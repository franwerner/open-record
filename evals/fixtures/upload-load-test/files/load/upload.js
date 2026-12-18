import http from "k6/http";

export default function () {
  http.post("http://localhost:8080/uploads", "x".repeat(50 * 1024 * 1024));
}
