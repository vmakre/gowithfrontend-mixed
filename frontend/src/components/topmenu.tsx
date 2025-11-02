import { useState } from 'react';
import { Link }  from 'react-router-dom';

function NavMenu() {
   const [navigation, setNavigation] = useState<{ name: string; href: string; current: boolean }[]>([
    { name: 'Home', href: '/', current: true },
    { name: 'About', href: '/about', current: false },
    { name: 'Contact', href: '/contact', current: false },
  ]);
  
  const location = window.location;
  function classNames(...classes: any) {
    return classes.filter(Boolean).join(' ')
  }  

return (
      <nav className="relative bg-gray-800/50 after:pointer-events-none after:absolute after:inset-x-0 after:bottom-0 after:h-px after:bg-white/10">
            <div className="flex space-x-4 p-4 text-white">
                {navigation.map((item) => (
                 <Link
                    key={item.name}
                    to={item.href}
                    className={classNames(
                      location.pathname === item.href ? 'bg-gray-950/50 text-white' : 'text-gray-300 hover:bg-white/5 hover:text-white',
                      'rounded-md px-3 py-2 text-sm font-medium',
                    )}
                    onClick={ () => { setNavigation(navigation.map(navItem => navItem.name === item.name ? { ...navItem, current: true } : { ...navItem, current: false })) } }
                  >
                 {item.name}
                </Link>
              ))}
            </div>
     </nav>
)
}

export { NavMenu };