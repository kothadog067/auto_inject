FROM mcr.microsoft.com/windows:ltsc2019

SHELL ["powershell"]

RUN irm get.scoop.sh -outfile 'install.ps1' \
 && iex "& {$(irm get.scoop.sh)} -RunAsAdmin"

RUN Start-Process -Wait -PassThru msiexec -ArgumentList '/qn /i "https://windows-agent.datadoghq.com/datadog-agent-7-latest.amd64.msi" SITE="datadoghq.eu" DD_APM_INSTRUMENTATION_ENABLED="iis" DD_APM_INSTRUMENTATION_LIBRARIES="dotnet:3"' \

RUN scoop install dotnet-sdk 

RUN scoop bucket add java \
 && scoop install java/openjdk

# Create a sample java class we can test against
RUN echo 'public class Sample {{ public static void main(String ... args) {{ System.out.println(\"Hello \" + java.util.Arrays.toString(args)); }} }}' > Sample.java
RUN javac Sample.java
