import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import CommandTerminal from "./components/CommandTerminal.jsx";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Navigate to="/terminal" replace />} />
        <Route path="/terminal" element={<CommandTerminal />} />
      </Routes>
    </BrowserRouter>
  );
}
