import { useState } from 'react'
import { BrowserRouter, Routes, Route  } from 'react-router-dom';
import { NavMenu } from './components/topmenu';
import  SimpleFetchText   from './components/btnclick';
import reactLogo from './assets/react.svg'
import viteLogo from './assets/vite.svg'
import goLogo from './assets/go.svg'
import './App.css'

function App() {

const [count, setCount] = useState(0)

  return (
    <>
      <BrowserRouter forceRefresh={false} >
        <NavMenu />
      <Routes>
        <Route path="/" element={<h2>Home</h2>} />
        <Route path="/about" element={<About />} />
        <Route path="/contact" element={<Contact />} />
      </Routes>
    </BrowserRouter>
       <div style={{"display":"flex","justifyContent":"center","alignItems":"center"}}>
        <a href="https://vite.dev" style={{"float":"left"}} target="_blank">
          <img src={viteLogo} className="logo" alt="Vite logo" />
        </a>
        <a href="https://react.dev" style={{"float":"left"}} target="_blank">
          <img src={reactLogo} className="logo react" alt="React logo" />
        </a>
        <a href="https://go.dev" style={{"float":"left"}} target="_blank">
          <img src={goLogo} className="logo golang" alt="Go logo" />
        </a>
      </div>
      <h2> - Vite + React + Golang  - </h2>  
      <div className="card">
        <button onClick={() => setCount((count) => count + 1)}>
          count is {count}
        </button>
        <p>
          Edit <code>src/App.jsx</code> and save to test HMR
        </p>
       <SimpleFetchText />
      </div>
      <p className="read-the-docs">
        Click on the Vite and React logos to learn more
      </p>
    </>
  )
}
function Contact() {
  return   <h2>Contact Us</h2>
}
function About() {
  return <h2>About Us</h2>;
}
export default App
