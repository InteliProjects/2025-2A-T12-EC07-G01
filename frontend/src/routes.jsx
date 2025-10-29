import { BrowserRouter, Routes, Route } from "react-router-dom";
import Login from "./pages/Login/Login";
import Home from "./pages/Home/Home";
import Recommendation from "./pages/Recommendation/Recommendation";
import ExpandedMachineCard from "./pages/ExpandedMachineCard/ExpandedMachineCard";
import Map from "./pages/Map/Map";
import Reports from "./pages/Reports/Reports";


function AppRoutes() {
	return (
		<BrowserRouter>
			<Routes>
				<Route path="/" element={<Login />} />
				<Route path="/home" element={<Home />} />
				<Route path="/recommendation" element={<Recommendation />} />
        		<Route path="/map" element={<Map />} /> 
				<Route path="/reports" element={<Reports />} />
				<Route path="/expanded-machine" element={<ExpandedMachineCard />} />
			</Routes>
		</BrowserRouter>
	);
}

export default AppRoutes;
