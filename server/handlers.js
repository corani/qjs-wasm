// JS handlers for HTTP routes
const about = () => 
	"QuickJS in Go - Hello World!";

const contact = () => {
	return "Contact us at contact@example.com";
};

const hostname = () => {
	return `Hostname: ${getHostname()}`;
};

const add = (args) => {
  if (args.x == undefined || args.y == undefined) {
    return "pass parameters x and y"
  }

  return `${args.x} + ${args.y} = ${myAdd(args.x, args.y)}`;
}

export default {
  about,
  contact,
  hostname,
  add,
};
