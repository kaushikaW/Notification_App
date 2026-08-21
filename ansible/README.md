# Based on this inventory file, what hosts and groups do you currently have?
ansible-inventory -i aws_ec2.yml --graph

# ping all running EC2 instances:
ansible all -i aws_ec2.yml -m ping

# run command in all instances sudo apt update 
ansible all -i aws_ec2.yml -b -m apt -a "update_cache=yes"

ansible all -i aws_ec2.yml -b -m apt -a "name=tree state=present"

ansible all -i aws_ec2.yml -m command -a "tree"

ansible all -i aws_ec2.yml -m setup


# run playbook
ansible-playbook -i nginx.yml
ansible-playbook -i aws_ec2.yml auth_db.yml

# get public private ips
aws ec2 describe-instances \
  --region ap-south-1 \
  --filters "Name=instance-state-name,Values=running" \
  --query 'Reservations[].Instances[].[Tags[?Key==`Name`].Value|[0],PublicIpAddress,PrivateIpAddress]' \
  --output table